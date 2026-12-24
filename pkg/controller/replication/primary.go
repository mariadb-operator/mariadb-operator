package replication

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	ds "github.com/mariadb-operator/mariadb-operator/v26/pkg/datastructures"
	mxsclient "github.com/mariadb-operator/mariadb-operator/v26/pkg/maxscale/client"
	mxsclientset "github.com/mariadb-operator/mariadb-operator/v26/pkg/maxscale/clientset"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// primarySource is the CR the current primary Pod index has been obtained from.
type primarySource string

const (
	// primarySourceMariaDB means that the index comes from MariaDB's 'status.currentPrimaryPodIndex'.
	primarySourceMariaDB primarySource = "MariaDB"
	// primarySourceMaxScale means that the index comes from the server in Master state, as reported live by the MaxScale API.
	primarySourceMaxScale primarySource = "MaxScale"
)

// CurrentPrimary is the current primary Pod, along with the source it has been obtained from.
type CurrentPrimary struct {
	// podIndex is the index of the current primary Pod. It may be nil when MariaDB's 'status.currentPrimaryPodIndex' is not set yet.
	podIndex *int
	source   primarySource
}

func mariadbPrimary(mariadb *mariadbv1alpha1.MariaDB) CurrentPrimary {
	return CurrentPrimary{
		podIndex: mariadb.Status.CurrentPrimaryPodIndex,
		source:   primarySourceMariaDB,
	}
}

// resolveCurrentPrimary returns the current primary Pod.
//
// With MaxScale, 'status.currentPrimaryPodIndex' is copied from the cached MaxScale CR's 'status.primaryServer', which lags
// behind MaxScale while it switches over or fails over. Reconciling the replication with it may configure the Pod that
// MaxScale has just promoted as a replica of the old primary. Instead, the MaxScale API is queried live, via the MaxScale
// instance holding the cooperative monitoring lock, and the server in Master state is mapped to its Pod.
//
// It falls back to MariaDB's 'status.currentPrimaryPodIndex' when MaxScale is not enabled or not found, and when the MaxScale API
// cannot tell the primary: no instance holds the lock, the API is unreachable or no server is in Master state.
func (r *ReplicationReconciler) resolveCurrentPrimary(ctx context.Context, mariadb *mariadbv1alpha1.MariaDB,
	logger logr.Logger) (CurrentPrimary, error) {
	if !mariadb.IsMaxScaleEnabled() {
		return mariadbPrimary(mariadb), nil
	}
	mxs, err := r.refResolver.MaxScale(ctx, mariadb.Spec.MaxScaleRef, mariadb.Namespace)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return mariadbPrimary(mariadb), nil
		}
		return CurrentPrimary{}, fmt.Errorf("error getting MaxScale: %v", err)
	}

	client, err := mxsclientset.NewClientSet(mxs, r.refResolver).PrimaryClient(ctx)
	if err != nil {
		logger.V(1).Info("Unable to get MaxScale primary client. Using MariaDB primary", "err", err)
		return mariadbPrimary(mariadb), nil
	}
	if client == nil {
		logger.V(1).Info("MaxScale primary client not found. Using MariaDB primary")
		return mariadbPrimary(mariadb), nil
	}
	serverIdx, err := client.Server.ListIndex(ctx)
	if err != nil {
		logger.V(1).Info("Unable to list MaxScale servers. Using MariaDB primary", "err", err)
		return mariadbPrimary(mariadb), nil
	}

	return primaryServerPodIndex(mariadb, mxs, serverIdx, logger), nil
}

// primaryServerPodIndex maps the MaxScale server in Master state to its Pod index, based on the servers returned by the
// MaxScale API. It falls back to MariaDB's 'status.currentPrimaryPodIndex' when no server is in Master state, or when the
// Master server address cannot be mapped to a Pod.
func primaryServerPodIndex(mariadb *mariadbv1alpha1.MariaDB, mxs *mariadbv1alpha1.MaxScale,
	serverIdx ds.Index[mxsclient.Data[*mxsclient.ServerAttributes]], logger logr.Logger) CurrentPrimary {
	statusPrimaryPodIndex := mariadb.Status.CurrentPrimaryPodIndex

	for _, srv := range ds.Filter(serverIdx, mxs.ServerIDs()...) {
		if srv.Attributes == nil || !srv.Attributes.IsMaster() {
			continue
		}
		podIndex, err := mxs.ServerAddressPodIndex(mariadb, srv.Attributes.Parameters.Address)
		if err != nil {
			logger.V(1).Info("Unable to get MaxScale primary server Pod index. Using MariaDB primary", "server", srv.ID, "err", err)
			return mariadbPrimary(mariadb)
		}
		if statusPrimaryPodIndex != nil && *statusPrimaryPodIndex != *podIndex {
			logger.Info("MariaDB's 'status.currentPrimaryPodIndex' is stale. Using MaxScale primary", "mariadb-primary", *statusPrimaryPodIndex,
				"maxscale-primary", *podIndex)
		}
		return CurrentPrimary{
			podIndex: podIndex,
			source:   primarySourceMaxScale,
		}
	}
	logger.V(1).Info("MaxScale primary server not found. Using MariaDB primary")
	return mariadbPrimary(mariadb)
}
