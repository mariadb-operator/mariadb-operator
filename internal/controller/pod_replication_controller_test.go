package controller

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/go-logr/logr/funcr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	labels "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/labels"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/refresolver"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

func TestPodReplicationReportsNoFailoverCandidates(t *testing.T) {
	for _, tt := range []struct {
		name        string
		secondaries bool
		delay       time.Duration
	}{
		{name: "all replicas rejected", secondaries: true},
		{name: "no secondary pods"},
		{name: "failover delay is still active", secondaries: true, delay: time.Hour},
	} {
		t.Run(tt.name, func(t *testing.T) {
			const secretName = "synthetic-root-secret"
			var messages []string
			logger := funcr.New(func(_, message string) { messages = append(messages, message) }, funcr.Options{})
			ctx := log.IntoContext(t.Context(), logger)

			scheme := runtime.NewScheme()
			require.NoError(t, corev1.AddToScheme(scheme))
			require.NoError(t, mariadbv1alpha1.AddToScheme(scheme))
			mdb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "test-ns"},
			}
			mdb.Spec.Replicas = 3
			mdb.Spec.RootPasswordSecretKeyRef.Name = secretName
			mdb.Spec.RootPasswordSecretKeyRef.Key = "password"
			mdb.Spec.Replication = &mariadbv1alpha1.Replication{
				Enabled: true,
				Primary: mariadbv1alpha1.PrimaryReplication{
					AutoFailover: ptr.To(true), PodIndex: ptr.To(0), AutoFailoverDelay: &metav1.Duration{Duration: tt.delay},
				},
			}
			mdb.Status.CurrentPrimaryPodIndex = ptr.To(0)
			mdb.Status.Replication = &mariadbv1alpha1.ReplicationStatus{
				Roles: map[string]mariadbv1alpha1.ReplicationRole{
					"db-0": mariadbv1alpha1.ReplicationRolePrimary,
					"db-1": mariadbv1alpha1.ReplicationRoleReplica,
					"db-2": mariadbv1alpha1.ReplicationRoleReplica,
				},
			}
			pod := func(name string, ready corev1.ConditionStatus) *corev1.Pod {
				return &corev1.Pod{
					ObjectMeta: metav1.ObjectMeta{
						Name: name, Namespace: mdb.Namespace,
						Labels:      labels.NewLabelsBuilder().WithMariaDBSelectorLabels(mdb).Build(),
						Annotations: map[string]string{metadata.MariadbAnnotation: mdb.Name},
					},
					Status: corev1.PodStatus{Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: ready}}},
				}
			}
			primary := pod("db-0", corev1.ConditionFalse)
			objects := []client.Object{mdb, primary}
			if tt.secondaries {
				// The ready secondary fails credential resolution in the fake client,
				// allowing the SQL connection rejection path without opening a socket.
				objects = append(objects, pod("db-1", corev1.ConditionFalse), pod("db-2", corev1.ConditionTrue))
			}
			fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(mdb).WithObjects(objects...).
				WithInterceptorFuncs(interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch,
					list client.ObjectList, opts ...client.ListOption) error {
					if err := c.List(ctx, list, opts...); err != nil {
						return err
					}
					if pods, ok := list.(*corev1.PodList); ok {
						sort.Slice(pods.Items, func(i, j int) bool { return pods.Items[i].Name > pods.Items[j].Name })
					}
					return nil
				}}).Build()
			recorder := events.NewFakeRecorder(4)
			replication := NewPodReplicationController(fakeClient, recorder)
			controller := NewPodController("fake-pod-replication", fakeClient,
				refresolver.New(fakeClient), replication, []string{metadata.MariadbAnnotation})

			result, err := controller.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(primary)})
			require.NoError(t, err)
			if tt.delay == 0 {
				require.True(t, result.Requeue) //nolint:staticcheck // Verify the existing exponential-backoff path.
				require.Zero(t, result.RequeueAfter)
				require.Len(t, messages, 1)
				require.Contains(t, messages[0], "Automatic failover could not find a promotion candidate")
				require.NotContains(t, messages[0], secretName)
				if tt.secondaries {
					require.Contains(t, messages[0], `"rejected-replicas"=["db-1: PodNotReady" "db-2: SQLConnectionFailed"]`)
				} else {
					require.Contains(t, messages[0], `"secondary-pods"=0`)
				}
			} else {
				require.Equal(t, time.Second, result.RequeueAfter)
				require.Empty(t, messages)
			}
			require.Empty(t, recorder.Events)

			require.NoError(t, fakeClient.Get(ctx, client.ObjectKeyFromObject(mdb), mdb))
			require.Equal(t, 0, *mdb.Spec.Replication.Primary.PodIndex)
			require.Equal(t, 0, *mdb.Status.CurrentPrimaryPodIndex)
			require.NotNil(t, mdb.Status.CurrentPrimaryFailingSince)
		})
	}
}
