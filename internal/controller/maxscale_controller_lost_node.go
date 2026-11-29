package controller

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/sql"
	stsobj "github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	// maxScaleLostNodeDelay is how long the node of a MaxScale Pod must stay not Ready before the Pod is
	// force-deleted. It matches the default toleration of the node.kubernetes.io/unreachable taint.
	maxScaleLostNodeDelay = 5 * time.Minute
	// maxScaleMonitorActivityWindow bounds how long ago the MaxScale monitor of a live Pod last ran a query on a
	// MariaDB server. The monitor queries every server each monitor interval, a few seconds by default.
	maxScaleMonitorActivityWindow = 30 * time.Second
	// maxScaleLostNodeProbeTimeout bounds every liveness probe of a MaxScale Pod on a lost node.
	maxScaleLostNodeProbeTimeout = 5 * time.Second
)

// reconcileLostNodePods force-deletes MaxScale Pods whose node has not been Ready for maxScaleLostNodeDelay.
// Kubernetes never replaces a StatefulSet Pod on an unreachable node: the Pod stays Terminating until its kubelet
// confirms it stopped, so the MaxScale is gone until the node comes back, with nothing left to route or fail over.
// A Pod is only force-deleted when nothing shows it is still running: its admin API does not answer and no
// MariaDB server saw a recent query from its monitor. A node cut off from the operator but not from the
// databases would otherwise end up with two MaxScales acting on the same cluster.
func (r *MaxScaleReconciler) reconcileLostNodePods(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithName("lost-node")
	for podIndex := 0; podIndex < int(req.mxs.Spec.Replicas); podIndex++ {
		key := types.NamespacedName{
			Name:      stsobj.PodName(req.mxs.ObjectMeta, podIndex),
			Namespace: req.mxs.Namespace,
		}
		var pod corev1.Pod
		if err := r.Get(ctx, key, &pod); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			return ctrl.Result{}, fmt.Errorf("error getting MaxScale Pod: %v", err)
		}
		lostSince, err := r.podNodeLostSince(ctx, &pod)
		if err != nil {
			return ctrl.Result{}, err
		}
		if lostSince == nil || time.Since(*lostSince) < maxScaleLostNodeDelay {
			continue
		}
		podLogger := logger.WithValues("pod", pod.Name, "node", pod.Spec.NodeName, "node-not-ready-since", *lostSince)

		if alive, evidence := r.maxScalePodAlive(ctx, req, podIndex, &pod); alive {
			podLogger.Info("MaxScale Pod node is not Ready, but the Pod is still running. Skipping...", "evidence", evidence)
			continue
		}
		if err := r.forceDeleteLostNodePod(ctx, req.mxs, &pod, *lostSince, podLogger); err != nil {
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{}, nil
}

// podNodeLostSince returns since when the node of a Pod is not Ready, or nil when it is Ready, unknown or missing.
func (r *MaxScaleReconciler) podNodeLostSince(ctx context.Context, pod *corev1.Pod) (*time.Time, error) {
	if pod.Spec.NodeName == "" {
		return nil, nil
	}
	var node corev1.Node
	if err := r.Get(ctx, types.NamespacedName{Name: pod.Spec.NodeName}, &node); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("error getting node of MaxScale Pod: %v", err)
	}
	for _, cond := range node.Status.Conditions {
		if cond.Type != corev1.NodeReady {
			continue
		}
		if cond.Status == corev1.ConditionTrue || cond.LastTransitionTime.IsZero() {
			return nil, nil
		}
		since := cond.LastTransitionTime.Time
		return &since, nil
	}
	return nil, nil
}

// maxScalePodAlive reports whether anything shows the MaxScale Pod still running, and what. Any doubt counts as
// alive: a Pod that cannot be probed is never force-deleted.
func (r *MaxScaleReconciler) maxScalePodAlive(ctx context.Context, req *requestMaxScale, podIndex int,
	pod *corev1.Pod) (bool, string) {
	if r.maxScalePodAliveFn != nil {
		return r.maxScalePodAliveFn(ctx, req, podIndex, pod)
	}
	probeCtx, cancel := context.WithTimeout(ctx, maxScaleLostNodeProbeTimeout)
	defer cancel()

	mxsClient, err := r.clientWithPodIndex(probeCtx, req.mxs, podIndex)
	if err != nil {
		return true, fmt.Sprintf("the admin API client could not be built: %v", err)
	}
	if _, err := mxsClient.MaxScale.Get(probeCtx); err == nil {
		return true, "the admin API answers"
	}

	if req.mxs.Spec.MariaDBRef == nil {
		return true, "no MariaDB reference to check the monitor activity on"
	}
	mariadb, err := r.getMariaDB(ctx, req)
	if err != nil {
		return true, fmt.Sprintf("the MariaDB could not be read: %v", err)
	}
	for i := 0; i < int(mariadb.Spec.Replicas); i++ {
		active, err := r.recentMonitorActivity(probeCtx, mariadb, i, req.mxs.Spec.Auth.MonitorUsername, pod.Status.PodIP)
		if err != nil {
			continue
		}
		if active {
			return true, fmt.Sprintf("%s saw a query from its monitor in the last %s",
				stsobj.PodName(mariadb.ObjectMeta, i), maxScaleMonitorActivityWindow)
		}
	}
	return false, ""
}

// recentMonitorActivity reports whether a MariaDB server holds a connection of the MaxScale monitor user from the
// Pod IP that ran a query within maxScaleMonitorActivityWindow. The connection of a MaxScale that vanished stays
// open on the server, idle, until TCP keepalive or wait_timeout closes it.
func (r *MaxScaleReconciler) recentMonitorActivity(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB, podIndex int,
	monitorUser, podIP string) (bool, error) {
	if podIP == "" {
		return false, nil
	}
	sqlClient, err := sql.NewInternalClientWithPodIndex(ctx, mariadb, r.RefResolver, podIndex,
		sql.WithTimeout(maxScaleLostNodeProbeTimeout))
	if err != nil {
		return false, err
	}
	defer sqlClient.Close()
	rows, err := sqlClient.QueryColumnMaps(ctx,
		"SELECT USER AS user, HOST AS host, TIME AS time FROM information_schema.PROCESSLIST;")
	if err != nil {
		return false, err
	}
	return hasRecentMonitorConnection(rows, monitorUser, podIP), nil
}

func hasRecentMonitorConnection(rows []map[string]string, monitorUser, podIP string) bool {
	for _, row := range rows {
		if row["user"] != monitorUser {
			continue
		}
		host := row["host"]
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != podIP {
			continue
		}
		idle, err := strconv.ParseInt(row["time"], 10, 64)
		if err != nil || time.Duration(idle)*time.Second < maxScaleMonitorActivityWindow {
			return true
		}
	}
	return false
}

func (r *MaxScaleReconciler) forceDeleteLostNodePod(ctx context.Context, mxs *mariadbv1alpha1.MaxScale, pod *corev1.Pod,
	lostSince time.Time, logger logr.Logger) error {
	logger.Info("Force-deleting MaxScale Pod on a lost node")
	if err := r.Delete(ctx, pod, client.GracePeriodSeconds(0), client.Preconditions{UID: &pod.UID}); err != nil {
		if apierrors.IsNotFound(err) || apierrors.IsConflict(err) {
			return nil
		}
		return fmt.Errorf("error force-deleting MaxScale Pod: %v", err)
	}
	if r.Recorder != nil {
		r.Recorder.Eventf(
			mxs,
			nil,
			corev1.EventTypeWarning,
			mariadbv1alpha1.ReasonMaxScalePodForceDeleted,
			mariadbv1alpha1.ActionReconciling,
			"Force-deleted Pod %s: node %s has not been Ready since %s, and neither the admin API nor the monitor show it running",
			pod.Name,
			pod.Spec.NodeName,
			lostSince.UTC().Format(time.RFC3339),
		)
	}
	return nil
}
