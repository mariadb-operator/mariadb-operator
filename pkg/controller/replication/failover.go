package replication

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/gtid"
	mdbpod "github.com/mariadb-operator/mariadb-operator/v27/pkg/pod"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/refresolver"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/sql"
	mdbsts "github.com/mariadb-operator/mariadb-operator/v27/pkg/statefulset"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type FailoverHandler struct {
	client      client.Client
	refResolver *refresolver.RefResolver
	mariadb     *mariadbv1alpha1.MariaDB
	logger      logr.Logger
}

func NewFailoverHandler(client client.Client, mariadb *mariadbv1alpha1.MariaDB,
	logger logr.Logger) *FailoverHandler {
	return &FailoverHandler{
		client:      client,
		refResolver: refresolver.New(client),
		mariadb:     mariadb,
		logger:      logger,
	}
}

// NoPromotionCandidatesError reports the first rejection reason for each secondary Pod.
type NoPromotionCandidatesError struct {
	RejectedReplicas []string
}

func (e *NoPromotionCandidatesError) Error() string {
	if len(e.RejectedReplicas) == 0 {
		return "no promotion candidates were found"
	}
	return fmt.Sprintf("no promotion candidates were found: %s", strings.Join(e.RejectedReplicas, ", "))
}

// FurthestAdvancedReplica finds a candidate to be promoted as primary, taking into account replica status.
func (f *FailoverHandler) FurthestAdvancedReplica(ctx context.Context) (string, error) {
	pods, err := mdbpod.ListMariaDBSecondaryPods(ctx, f.client, f.mariadb)
	if err != nil {
		return "", fmt.Errorf("error listing secondary Pods: %v", err)
	}
	f.logger.Info("Finding candidates to be promoted to primary")

	candidates, rejected := f.findCandidates(ctx, pods)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].name < candidates[j].name
	})
	if len(candidates) == 0 {
		sort.Strings(rejected)
		return "", &NoPromotionCandidatesError{RejectedReplicas: rejected}
	}
	f.logger.Info("Found promotion candidates", "candidates", getCandidateNames(candidates))

	furthestAdvanced := f.furthestAdvancedCandidate(candidates)
	if furthestAdvanced == nil {
		return "", errors.New("no furthest advanced candidate was found")
	}
	return furthestAdvanced.name, nil
}

type promotionCandidate struct {
	name           string
	gtidCurrentPos *gtid.Gtid
}

func (f *FailoverHandler) findCandidates(ctx context.Context, pods []corev1.Pod) (candidates []promotionCandidate, rejected []string) {
	candidates = make([]promotionCandidate, 0, len(pods))
	rejected = make([]string, 0, len(pods))
	for _, pod := range pods {
		podLogger := f.logger.WithValues("name", pod.Name)
		reject := func(reason string) {
			rejected = append(rejected, pod.Name+": "+reason)
		}

		if !mdbpod.PodReady(&pod) {
			podLogger.Info("Pod not ready. Skipping...")
			reject("PodNotReady")
			continue
		}
		podIndex, err := mdbsts.PodIndex(pod.Name)
		if err != nil {
			podLogger.Info("Invalid Pod name. Skipping...", "err", err)
			reject("InvalidPodName")
			continue
		}

		sqlClient, err := sql.NewInternalClientWithPodIndex(ctx, f.mariadb, f.refResolver, *podIndex, sql.WithTimeout(3*time.Second))
		if err != nil {
			podLogger.Info("Unable to create SQL connection. Skipping...", "err", err)
			reject("SQLConnectionFailed")
			continue
		}
		defer sqlClient.Close()

		status, err := sqlClient.ReplicaStatus(ctx, podLogger)
		if err != nil {
			podLogger.Info("Unable to get replica status Skipping...", "err", err)
			reject("ReplicaStatusUnavailable")
			continue
		}

		slaveIORunning := ptr.Deref(status.SlaveIORunning, false)
		if !slaveIORunning {
			podLogger.Info("IO thread not running. Skipping...")
			reject("ReplicaIOThreadStopped")
			continue
		}
		slaveSQLRunning := ptr.Deref(status.SlaveSQLRunning, false)
		if !slaveSQLRunning {
			podLogger.Info("SQL thread not running. Skipping...")
			reject("ReplicaSQLThreadStopped")
			continue
		}

		gtidDomainId, err := sqlClient.GtidDomainId(ctx)
		if err != nil {
			podLogger.Info("Error getting GTID domain ID. Skipping...", "err", err)
			reject("GTIDDomainUnavailable")
			continue
		}

		hasRelayLogEvents, err := HasRelayLogEvents(status, *gtidDomainId, podLogger)
		if err != nil {
			podLogger.Info("Error checking relay log events. Skipping...", "err", err)
			reject("RelayLogCheckFailed")
			continue
		}
		if hasRelayLogEvents {
			podLogger.Info("Detected events in relay log. Skipping...")
			reject("RelayLogPending")
			continue
		}

		if status.GtidCurrentPos == nil {
			podLogger.Info("GTID current position not set. Skipping...")
			reject("GTIDPositionMissing")
			continue
		}
		gtidCurrentPos, err := gtid.ParseGtidWithDomainId(*status.GtidCurrentPos, *gtidDomainId, f.logger)
		if err != nil {
			podLogger.Info("Error parsing GTID current position. Skipping...", "err", err)
			reject("GTIDPositionInvalid")
			continue
		}

		candidates = append(candidates, promotionCandidate{
			name:           pod.Name,
			gtidCurrentPos: gtidCurrentPos,
		})
	}
	return candidates, rejected
}

func (f *FailoverHandler) furthestAdvancedCandidate(candidates []promotionCandidate) *promotionCandidate {
	var furthestAdvanced *promotionCandidate
	for i := range candidates {
		c := &candidates[i]
		candidateLogger := f.logger.WithValues("candidate", c.name)

		if c.gtidCurrentPos == nil {
			candidateLogger.Info("GTID position not set. Skipping...")
			continue
		}
		if furthestAdvanced == nil {
			furthestAdvanced = c
			continue
		}

		greaterThan, err := c.gtidCurrentPos.GreaterThan(furthestAdvanced.gtidCurrentPos)
		if err != nil {
			candidateLogger.Info("Error comparing GTID values. Skipping...", "err", err)
			continue
		}
		if greaterThan {
			furthestAdvanced = c
		}
	}
	return furthestAdvanced
}

func getCandidateNames(candidates []promotionCandidate) []string {
	names := make([]string, len(candidates))
	for i, c := range candidates {
		names[i] = c.name
	}
	return names
}
