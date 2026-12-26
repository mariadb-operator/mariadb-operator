package standalone

import (
	"context"
	"net/http"
	"time"

	"github.com/go-logr/logr"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/agent/handler"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/agent/router"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/environment"
	mdbhttp "github.com/mariadb-operator/mariadb-operator/v27/pkg/http"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/sql"
	"k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// StandaloneProbe checks that the local mariadbd instance is able to serve queries.
type StandaloneProbe struct {
	mariadbResolver *handler.MariaDBResolver
	env             *environment.PodEnvironment
	responseWriter  *mdbhttp.ResponseWriter
	livenessLogger  logr.Logger
	readinessLogger logr.Logger
}

var requestTimeout = 3 * time.Second

func NewStandaloneProbe(env *environment.PodEnvironment, k8sClient ctrlclient.Client,
	responseWriter *mdbhttp.ResponseWriter, logger *logr.Logger) router.ProbeHandler {
	return &StandaloneProbe{
		mariadbResolver: handler.NewMariaDBResolver(k8sClient, types.NamespacedName{
			Name:      env.MariadbName,
			Namespace: env.PodNamespace,
		}),
		env:             env,
		responseWriter:  responseWriter,
		livenessLogger:  logger.WithName("liveness"),
		readinessLogger: logger.WithName("readiness"),
	}
}

func (p *StandaloneProbe) Liveness(w http.ResponseWriter, r *http.Request) {
	p.livenessLogger.V(1).Info("Liveness Probe started")
	p.probe(w, p.livenessLogger)
}

func (p *StandaloneProbe) Readiness(w http.ResponseWriter, r *http.Request) {
	p.readinessLogger.V(1).Info("Readiness Probe started")

	k8sCtx, k8sCancel := context.WithTimeout(context.Background(), requestTimeout)
	defer k8sCancel()

	if p.pendingBinlogReplay(k8sCtx) {
		p.readinessLogger.Info("MariaDB has pending binlog replay")
		p.responseWriter.WriteError(w, "MariaDB has pending binlog replay")
		return
	}

	p.probe(w, p.readinessLogger)
}

// pendingBinlogReplay reports whether binlog replay is pending. The resolver falls back to
// the last known MariaDB copy when the Kubernetes API is unreachable, so an API outage does
// not take healthy Pods out of the Services' endpoints.
func (p *StandaloneProbe) pendingBinlogReplay(ctx context.Context) bool {
	mdb, err := p.mariadbResolver.Get(ctx)
	if err != nil {
		p.readinessLogger.Error(err, "error getting MariaDB. Assuming no pending binlog replay")
		return false
	}
	return mdb.HasPendingBinlogReplay()
}

// probe is used for both Liveness and Readiness.
//
// It is the agent-based equivalent of the default 'SELECT 1' exec probe, with the advantage
// that the root password held by the agent can be updated at runtime without restarting the Pod.
func (p *StandaloneProbe) probe(w http.ResponseWriter, logger logr.Logger) {
	sqlCtx, sqlCancel := context.WithTimeout(context.Background(), requestTimeout)
	defer sqlCancel()

	sqlClient, err := sql.NewLocalClientWithPodEnv(sqlCtx, p.env, sql.WithTimeout(requestTimeout))
	if err != nil {
		logger.Error(err, "error getting SQL client")
		p.responseWriter.WriteErrorf(w, "error getting SQL client: %v", err)
		return
	}
	defer sqlClient.Close()

	if err := sqlClient.Exec(sqlCtx, "SELECT 1"); err != nil {
		logger.Error(err, "error querying MariaDB")
		p.responseWriter.WriteErrorf(w, "error querying MariaDB: %v", err)
		return
	}

	p.responseWriter.WriteOK(w, nil)
}
