package handler

import (
	"context"
	"sync/atomic"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// MariaDBResolver returns the MariaDB resource managed by the local Pod, caching the last
// successfully read copy. When the Kubernetes API is unreachable, Get returns the cached
// copy instead of an error, so probe handlers can keep reporting the last known state
// instead of taking healthy Pods out of the Services' endpoints on an API outage. Before
// any successful read, Get returns the error.
type MariaDBResolver struct {
	k8sClient  ctrlclient.Client
	mariadbKey types.NamespacedName
	lastKnown  atomic.Pointer[mariadbv1alpha1.MariaDB]
}

func NewMariaDBResolver(k8sClient ctrlclient.Client, mariadbKey types.NamespacedName) *MariaDBResolver {
	return &MariaDBResolver{
		k8sClient:  k8sClient,
		mariadbKey: mariadbKey,
	}
}

func (g *MariaDBResolver) Get(ctx context.Context) (*mariadbv1alpha1.MariaDB, error) {
	var mdb mariadbv1alpha1.MariaDB
	if err := g.k8sClient.Get(ctx, g.mariadbKey, &mdb); err != nil {
		if last := g.lastKnown.Load(); last != nil {
			return last, nil
		}
		return nil, err
	}
	g.lastKnown.Store(&mdb)
	return &mdb, nil
}
