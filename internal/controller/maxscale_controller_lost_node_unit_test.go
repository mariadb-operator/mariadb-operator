package controller

import (
	"context"
	"strings"
	"testing"
	"time"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func lostNodeTestNode(name string, status corev1.ConditionStatus, since time.Duration) *corev1.Node {
	return &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Status: corev1.NodeStatus{
			Conditions: []corev1.NodeCondition{
				{
					Type:               corev1.NodeReady,
					Status:             status,
					LastTransitionTime: metav1.NewTime(time.Now().Add(-since)),
				},
			},
		},
	}
}

func TestReconcileLostNodePods(t *testing.T) {
	const (
		namespace = "sms"
		nodeName  = "x99-tf"
	)
	tests := []struct {
		name        string
		node        *corev1.Node
		alive       bool
		wantProbed  bool
		wantDeleted bool
	}{
		{
			name: "Ready node",
			node: lostNodeTestNode(nodeName, corev1.ConditionTrue, time.Hour),
		},
		{
			name: "node not Ready for less than the delay",
			node: lostNodeTestNode(nodeName, corev1.ConditionUnknown, time.Minute),
		},
		{
			name:       "node lost but the Pod still runs",
			node:       lostNodeTestNode(nodeName, corev1.ConditionUnknown, 10*time.Minute),
			alive:      true,
			wantProbed: true,
		},
		{
			name:        "node lost and nothing shows the Pod running",
			node:        lostNodeTestNode(nodeName, corev1.ConditionUnknown, 10*time.Minute),
			wantProbed:  true,
			wantDeleted: true,
		},
		{
			name:        "node reported not Ready",
			node:        lostNodeTestNode(nodeName, corev1.ConditionFalse, 10*time.Minute),
			wantProbed:  true,
			wantDeleted: true,
		},
		{
			name: "node object gone",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			maxscale := &mariadbv1alpha1.MaxScale{
				ObjectMeta: metav1.ObjectMeta{Name: "maxscale", Namespace: namespace},
				Spec:       mariadbv1alpha1.MaxScaleSpec{Replicas: 2},
			}
			pod := &corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{Name: "maxscale-0", Namespace: namespace, UID: "maxscale-0-uid"},
				Spec:       corev1.PodSpec{NodeName: nodeName},
				Status:     corev1.PodStatus{PodIP: "10.42.5.17"},
			}
			scheme := runtime.NewScheme()
			for _, add := range []func(*runtime.Scheme) error{mariadbv1alpha1.AddToScheme, corev1.AddToScheme} {
				if err := add(scheme); err != nil {
					t.Fatalf("error adding scheme: %v", err)
				}
			}
			objects := []client.Object{maxscale, pod}
			if tt.node != nil {
				objects = append(objects, tt.node)
			}
			fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
			recorder := events.NewFakeRecorder(10)
			var probed []int
			reconciler := &MaxScaleReconciler{
				Client:   fakeClient,
				Recorder: recorder,
				maxScalePodAliveFn: func(_ context.Context, _ *requestMaxScale, podIndex int, _ *corev1.Pod) (bool, string) {
					probed = append(probed, podIndex)
					return tt.alive, "admin API answers"
				},
			}

			result, err := reconciler.reconcileLostNodePods(context.Background(), &requestMaxScale{mxs: maxscale})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !result.IsZero() {
				t.Fatalf("unexpected result: %+v", result)
			}
			if tt.wantProbed != (len(probed) == 1 && probed[0] == 0) {
				t.Fatalf("unexpected probes: %v", probed)
			}

			var stored corev1.Pod
			err = fakeClient.Get(context.Background(), types.NamespacedName{Name: pod.Name, Namespace: namespace}, &stored)
			if deleted := apierrors.IsNotFound(err); deleted != tt.wantDeleted {
				t.Fatalf("unexpected Pod deletion: deleted=%t, err=%v", deleted, err)
			}
			select {
			case event := <-recorder.Events:
				if !tt.wantDeleted || !strings.Contains(event, mariadbv1alpha1.ReasonMaxScalePodForceDeleted) ||
					!strings.Contains(event, "node x99-tf has not been Ready since") {
					t.Fatalf("unexpected event: %s", event)
				}
			default:
				if tt.wantDeleted {
					t.Fatal("expected a force-delete event")
				}
			}
		})
	}
}

func TestHasRecentMonitorConnection(t *testing.T) {
	const (
		monitorUser = "maxscale-monitor"
		podIP       = "10.42.5.17"
	)
	row := func(user, host, idle string) map[string]string {
		return map[string]string{"user": user, "host": host, "time": idle}
	}
	tests := []struct {
		name string
		rows []map[string]string
		want bool
	}{
		{
			name: "monitor queried seconds ago",
			rows: []map[string]string{row(monitorUser, podIP+":41522", "1")},
			want: true,
		},
		{
			name: "monitor connection idle since the node was lost",
			rows: []map[string]string{row(monitorUser, podIP+":41522", "612")},
		},
		{
			name: "monitor of another MaxScale Pod",
			rows: []map[string]string{row(monitorUser, "10.42.0.9:50211", "1")},
		},
		{
			name: "application connection from the Pod",
			rows: []map[string]string{row("app", podIP+":41600", "0")},
		},
		{
			name: "host without a port",
			rows: []map[string]string{row(monitorUser, podIP, "2")},
			want: true,
		},
		{
			name: "unreadable idle time counts as active",
			rows: []map[string]string{row(monitorUser, podIP+":41522", "")},
			want: true,
		},
		{
			name: "no connections",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasRecentMonitorConnection(tt.rows, monitorUser, podIP); got != tt.want {
				t.Fatalf("unexpected result: got %t, want %t", got, tt.want)
			}
		})
	}
}

func TestPodNodeLostSinceWithoutNode(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatalf("error adding scheme: %v", err)
	}
	reconciler := &MaxScaleReconciler{Client: fake.NewClientBuilder().WithScheme(scheme).Build()}
	since, err := reconciler.podNodeLostSince(context.Background(), &corev1.Pod{})
	if err != nil || since != nil {
		t.Fatalf("expected an unscheduled Pod to have no lost node, got %v, %v", since, err)
	}
}
