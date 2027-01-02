package controller

import (
	"context"
	"sort"
	"time"

	"github.com/go-logr/logr/funcr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	labels "github.com/mariadb-operator/mariadb-operator/v27/pkg/builder/labels"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/refresolver"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/log"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("PodReplication", Label("basic"), func() {
	type test struct {
		secondaries bool
		delay       time.Duration
	}

	DescribeTable("reports no failover candidates",
		func(tc test) {
			const secretName = "synthetic-root-secret"
			var messages []string
			logger := funcr.New(func(_, message string) { messages = append(messages, message) }, funcr.Options{})
			ctx := log.IntoContext(testCtx, logger)

			scheme := runtime.NewScheme()
			utilruntime.Must(corev1.AddToScheme(scheme))
			utilruntime.Must(mariadbv1alpha1.AddToScheme(scheme))
			mdb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "test-ns"},
			}
			mdb.Spec.Replicas = 3
			mdb.Spec.RootPasswordSecretKeyRef.Name = secretName
			mdb.Spec.RootPasswordSecretKeyRef.Key = "password"
			mdb.Spec.Replication = &mariadbv1alpha1.Replication{
				Enabled: true,
				Primary: mariadbv1alpha1.PrimaryReplication{
					AutoFailover: ptr.To(true), PodIndex: ptr.To(0), AutoFailoverDelay: &metav1.Duration{Duration: tc.delay},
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
			if tc.secondaries {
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
			Expect(err).NotTo(HaveOccurred())
			if tc.delay == 0 {
				Expect(result.Requeue).To(BeTrue()) //nolint:staticcheck // Verify the existing exponential-backoff path.
				Expect(result.RequeueAfter).To(BeZero())
				Expect(messages).To(HaveLen(1))
				Expect(messages[0]).To(ContainSubstring("Automatic failover could not find a promotion candidate"))
				Expect(messages[0]).NotTo(ContainSubstring(secretName))
				if tc.secondaries {
					Expect(messages[0]).To(ContainSubstring(`"rejected-replicas"=["db-1: PodNotReady" "db-2: SQLConnectionFailed"]`))
				} else {
					Expect(messages[0]).To(ContainSubstring(`"rejected-replicas"=[]`))
				}
			} else {
				Expect(result.RequeueAfter).To(Equal(time.Second))
				Expect(messages).To(BeEmpty())
			}
			Expect(recorder.Events).To(BeEmpty())

			Expect(fakeClient.Get(ctx, client.ObjectKeyFromObject(mdb), mdb)).To(Succeed())
			Expect(*mdb.Spec.Replication.Primary.PodIndex).To(Equal(0))
			Expect(*mdb.Status.CurrentPrimaryPodIndex).To(Equal(0))
			Expect(mdb.Status.CurrentPrimaryFailingSince).NotTo(BeNil())
		},
		Entry("all replicas rejected", test{secondaries: true}),
		Entry("no secondary pods", test{}),
		Entry("failover delay is still active", test{secondaries: true, delay: time.Hour}),
	)
})
