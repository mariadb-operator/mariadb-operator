package controller

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/go-logr/logr"
	"github.com/hashicorp/go-multierror"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/builder"
	labels "github.com/mariadb-operator/mariadb-operator/v27/pkg/builder/labels"
	condition "github.com/mariadb-operator/mariadb-operator/v27/pkg/condition"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/auth"
	certctrl "github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/certificate"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/deployment"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/pdb"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/rbac"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/secret"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/service"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/servicemonitor"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/controller/statefulset"
	ds "github.com/mariadb-operator/mariadb-operator/v27/pkg/datastructures"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/discovery"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/environment"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/hash"
	mxsclient "github.com/mariadb-operator/mariadb-operator/v27/pkg/maxscale/client"
	mxsconfig "github.com/mariadb-operator/mariadb-operator/v27/pkg/maxscale/config"
	mxsstate "github.com/mariadb-operator/mariadb-operator/v27/pkg/maxscale/state"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/pod"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/refresolver"
	stsobj "github.com/mariadb-operator/mariadb-operator/v27/pkg/statefulset"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	klabels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

var maxScaleFinalizerName = "maxscale.k8s.mariadb.com/finalizer"

// MaxScaleReconciler reconciles a MaxScale object
type MaxScaleReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder events.EventRecorder

	Builder        *builder.Builder
	ConditionReady *condition.Ready
	Environment    *environment.OperatorEnv
	RefResolver    *refresolver.RefResolver
	Discovery      *discovery.Discovery

	SecretReconciler         *secret.SecretReconciler
	RBACReconciler           *rbac.RBACReconciler
	AuthReconciler           *auth.AuthReconciler
	StatefulSetReconciler    *statefulset.StatefulSetReconciler
	ServiceReconciler        *service.ServiceReconciler
	PDBReconciler            *pdb.PDBReconciler
	DeploymentReconciler     *deployment.DeploymentReconciler
	ServiceMonitorReconciler *servicemonitor.ServiceMonitorReconciler
	CertReconciler           *certctrl.CertReconciler

	SuspendEnabled bool

	RequeueInterval time.Duration
	LogMaxScale     bool
}

type requestMaxScale struct {
	mxs           *mariadbv1alpha1.MaxScale
	client        *mxsclient.Client
	primaryClient *mxsclient.Client
	podClientSet  map[string]*mxsclient.Client
}

type reconcileFnMaxScale func(context.Context, *requestMaxScale) (ctrl.Result, error)

type reconcilePhaseMaxScale struct {
	name      string
	reconcile reconcileFnMaxScale
}

//+kubebuilder:rbac:groups=k8s.mariadb.com,resources=maxscales,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=k8s.mariadb.com,resources=maxscales/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=k8s.mariadb.com,resources=maxscales/finalizers,verbs=update
//+kubebuilder:rbac:groups=k8s.mariadb.com,resources=users;grants;connections,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups="",resources=services,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups="",resources=secrets,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups="",resources=events,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=list;deletecollection
//+kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups=policy,resources=poddisruptionbudgets,verbs=list;watch;create;patch;delete
//+kubebuilder:rbac:groups=apps,resources=deployments,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups=monitoring.coreos.com,resources=servicemonitors,verbs=list;watch;create;patch
//+kubebuilder:rbac:groups=cert-manager.io,resources=certificates,verbs=list;watch;create;patch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *MaxScaleReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithName("maxscale")
	var mxs mariadbv1alpha1.MaxScale
	if err := r.Get(ctx, req.NamespacedName, &mxs); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	request := &requestMaxScale{
		mxs: &mxs,
	}

	phases := []reconcilePhaseMaxScale{
		{
			name:      "Finalizer",
			reconcile: r.reconcileFinalizer,
		},
		{
			name:      "Spec",
			reconcile: r.setSpecDefaults,
		},
		{
			name:      "Status",
			reconcile: r.reconcileStatus,
		},
		{
			name:      "Suspend",
			reconcile: r.reconcileSuspend,
		},
		{
			name:      "Secret",
			reconcile: r.reconcileSecret,
		},
		{
			name:      "TLS",
			reconcile: r.reconcileTLS,
		},
		{
			name:      "Auth",
			reconcile: r.reconcileAuth,
		},
		{
			name:      "ServiceAccount",
			reconcile: r.reconcileServiceAccount,
		},
		{
			name:      "StatefulSet",
			reconcile: r.reconcileStatefulSet,
		},
		{
			name:      "PodDisruptionBudget",
			reconcile: r.reconcilePodDisruptionBudget,
		},
		{
			name:      "Kubernetes Service",
			reconcile: r.reconcileService,
		},
		{
			name:      "StatefulSet Ready",
			reconcile: r.ensureStatefulSetReady,
		},
		{
			name:      "Client",
			reconcile: r.setupClients,
		},
		{
			name:      "Admin",
			reconcile: r.reconcileAdmin,
		},
		{
			name:      "Init",
			reconcile: r.reconcileInit,
		},
		{
			name:      "Sync",
			reconcile: r.reconcileSync,
		},
		{
			name:      "Primary Server",
			reconcile: r.ensurePrimaryServer,
		},
		{
			name:      "Servers",
			reconcile: r.reconcileChangedServers,
		},
		// After Servers: the fence needs the API client (set by the Client phase)
		// and the servers to already exist. The Auth phase above does not block
		// this while a replay is pending when the auth Users already exist
		// (see reconcileAuth), which is the recreated-MariaDB case.
		{
			name:      "Server Maintenance (pending binlog replay)",
			reconcile: r.reconcilePendingBinlogReplayServerMaintenance,
		},
		{
			name:      "Filters",
			reconcile: r.reconcileChangedFilters,
		},
		{
			name:      "Monitor",
			reconcile: r.reconcileChangedMonitor,
		},
		{
			name:      "Monitor State",
			reconcile: r.reconcileMonitorState,
		},
		{
			name:      "Services and Listeners",
			reconcile: r.reconcileChangedServicesAndListeners,
		},
		{
			name:      "Service State",
			reconcile: r.reconcileServiceState,
		},
		{
			name:      "Listener State",
			reconcile: r.reconcileListenerState,
		},
		{
			name:      "Switchover",
			reconcile: r.reconcileSwitchover,
		},
		{
			name:      "Connection",
			reconcile: r.reconcileConnection,
		},
		{
			name:      "Metrics",
			reconcile: r.reconcileMetrics,
		},
	}

	for _, p := range phases {
		logger.V(1).Info(fmt.Sprintf("Reconcile phase %s", p.name), "phase", p.name)
		result, err := p.reconcile(ctx, request)
		if err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			if err := r.handleError(ctx, &mxs, err, r.handleConfigSyncConflict); err != nil {
				return ctrl.Result{}, fmt.Errorf("error reconciling phase %s: %v", p.name, err)
			}
		}
		if !result.IsZero() {
			return result, err
		}
	}

	return r.requeueResult(ctx, &mxs)
}

type errorHandler func(ctx context.Context, mxs *mariadbv1alpha1.MaxScale, err error) error

func (r *MaxScaleReconciler) handleError(ctx context.Context, mxs *mariadbv1alpha1.MaxScale,
	err error, handlers ...errorHandler) error {
	var errBundle *multierror.Error
	errBundle = multierror.Append(errBundle, err)

	for _, handler := range handlers {
		handlerErr := handler(ctx, mxs, err)
		errBundle = multierror.Append(errBundle, handlerErr)
	}

	patchErr := r.patchStatus(ctx, mxs, func(s *mariadbv1alpha1.MaxScaleStatus) error {
		r.ConditionReady.PatcherFailed(err.Error())(s)
		return nil
	})
	if apierrors.IsNotFound(patchErr) {
		errBundle = multierror.Append(errBundle, patchErr)
	}

	return errBundle.ErrorOrNil()
}

func (r *MaxScaleReconciler) reconcileFinalizer(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if !req.mxs.IsBeingDeleted() {
		if !controllerutil.ContainsFinalizer(req.mxs, maxScaleFinalizerName) {

			if err := r.patch(ctx, req.mxs, func(mxs *mariadbv1alpha1.MaxScale) {
				controllerutil.AddFinalizer(req.mxs, maxScaleFinalizerName)
			}); err != nil {
				return ctrl.Result{}, fmt.Errorf("error adding finalizer: %v", err)
			}
		}
		return ctrl.Result{}, nil
	}
	var bundleErr *multierror.Error

	deleteOpts := &client.DeleteAllOfOptions{
		ListOptions: client.ListOptions{
			LabelSelector: klabels.SelectorFromSet(
				labels.NewLabelsBuilder().
					WithMaxScaleSelectorLabels(req.mxs).
					Build(),
			),
			Namespace: req.mxs.Namespace,
		},
	}
	if err := r.DeleteAllOf(ctx, &corev1.PersistentVolumeClaim{}, deleteOpts); err != nil {
		bundleErr = multierror.Append(bundleErr, fmt.Errorf("error deleting PVCs: %v", err))
	}

	if req.mxs.Spec.Config.Sync != nil {
		sql, err := r.getPrimarySqlClient(ctx, req.mxs)
		if err != nil {
			bundleErr = multierror.Append(bundleErr, fmt.Errorf("error getting primary SQL client: %v", err))
		}
		if err == nil {
			defer sql.Close()
		}

		if sql != nil {
			if err := sql.DropMaxScaleConfig(ctx); err != nil {
				bundleErr = multierror.Append(bundleErr, fmt.Errorf("error dropping maxscale_config table: %v", err))
			}
		}
	}

	if err := bundleErr.ErrorOrNil(); err != nil {
		log.FromContext(ctx).Error(err, "error finalizing Maxscale")
	}

	if err := r.patch(ctx, req.mxs, func(mxs *mariadbv1alpha1.MaxScale) {
		controllerutil.RemoveFinalizer(req.mxs, maxScaleFinalizerName)
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error removing finalizer: %v", err)
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) setSpecDefaults(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if req.mxs.Spec.MariaDBRef != nil {
		if err := r.setMariadbDefaults(ctx, req); err != nil {
			return ctrl.Result{}, fmt.Errorf("error setting MariaDB defaults: %v", err)
		}
	}
	if err := r.patch(ctx, req.mxs, func(mxs *mariadbv1alpha1.MaxScale) {
		mxs.SetDefaults(r.Environment, nil)
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error setting defaults: %v", err)
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) setMariadbDefaults(ctx context.Context, req *requestMaxScale) error {
	mdb, err := r.getMariaDB(ctx, req)
	if err != nil {
		return err
	}
	replicas := mdb.MaxScaleServerReplicas()
	servers := make([]mariadbv1alpha1.MaxScaleServer, replicas)
	for i := 0; i < replicas; i++ {
		name := stsobj.PodName(mdb.ObjectMeta, i)
		address := stsobj.PodFQDNWithService(mdb.ObjectMeta, i, mdb.InternalServiceKey().Name)

		var server mariadbv1alpha1.MaxScaleServer
		if i < len(req.mxs.Spec.Servers) {
			server = req.mxs.Spec.Servers[i]
		} else {
			server = mariadbv1alpha1.MaxScaleServer{
				Name:    name,
				Address: address,
				Port:    mdb.Spec.Port,
			}
		}
		servers[i] = server
	}

	monitorModule := mariadbv1alpha1.MonitorModuleMariadb
	monitorParams := map[string]string{
		"auto_failover":                "true",
		"auto_rejoin":                  "true",
		"switchover_on_low_disk_space": "true",
	}
	if mdb.IsGaleraEnabled() {
		monitorModule = mariadbv1alpha1.MonitorModuleGalera
		monitorParams = nil
	}

	return r.patch(ctx, req.mxs, func(mxs *mariadbv1alpha1.MaxScale) {
		mxs.Spec.Servers = servers
		mxs.Spec.Monitor.Module = monitorModule
		if mxs.Spec.Monitor.Params == nil {
			mxs.Spec.Monitor.Params = monitorParams
		}
		mxs.SetDefaults(r.Environment, mdb)
	})
}

func (r *MaxScaleReconciler) getMariaDB(ctx context.Context, req *requestMaxScale) (*mariadbv1alpha1.MariaDB, error) {
	if req.mxs.Spec.MariaDBRef == nil {
		return nil, errors.New("'spec.mariaDbRef' must be set")
	}
	mdb, err := r.RefResolver.MariaDB(ctx, req.mxs.Spec.MariaDBRef, req.mxs.Namespace)
	if err != nil {
		var errBundle *multierror.Error
		errBundle = multierror.Append(errBundle, err)

		patcher := r.ConditionReady.PatcherRefResolver(err, mdb)
		patchErr := r.patchStatus(ctx, req.mxs, func(mss *mariadbv1alpha1.MaxScaleStatus) error {
			patcher(mss)
			return nil
		})
		errBundle = multierror.Append(errBundle, patchErr)

		return nil, fmt.Errorf("error getting MariaDB: %v", errBundle)
	}
	return mdb, nil
}

func (r *MaxScaleReconciler) reconcileSuspend(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if req.mxs.IsSuspended() {
		log.FromContext(ctx).V(1).Info("MaxScale is suspended. Skipping...")
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) reconcileSecret(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	mxs := req.mxs
	secretKeyRef := mxs.ConfigSecretKeyRef()
	config, err := mxsconfig.Config(mxs)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting MaxScale config: %v", err)
	}

	secretReq := secret.SecretRequest{
		Owner:    mxs,
		Metadata: []*mariadbv1alpha1.Metadata{req.mxs.Spec.InheritMetadata},
		Key: types.NamespacedName{
			Name:      secretKeyRef.Name,
			Namespace: mxs.Namespace,
		},
		Data: map[string][]byte{
			secretKeyRef.Key: config,
		},
	}
	if err := r.SecretReconciler.Reconcile(ctx, &secretReq); err != nil {
		return ctrl.Result{}, fmt.Errorf("error reconciling config Secret: %v", err)
	}

	randomPasswordKeys := []mariadbv1alpha1.GeneratedSecretKeyRef{
		mxs.Spec.Auth.AdminPasswordSecretKeyRef,
		mxs.Spec.Auth.ClientPasswordSecretKeyRef,
		mxs.Spec.Auth.ServerPasswordSecretKeyRef,
		mxs.Spec.Auth.MonitorPasswordSecretKeyRef,
	}
	if mxs.Spec.Auth.SyncPasswordSecretKeyRef != nil {
		randomPasswordKeys = append(randomPasswordKeys, *mxs.Spec.Auth.SyncPasswordSecretKeyRef)
	}
	if mxs.AreMetricsEnabled() {
		randomPasswordKeys = append(randomPasswordKeys, mxs.Spec.Auth.MetricsPasswordSecretKeyRef)
	}

	for _, secretKeyRef := range randomPasswordKeys {
		if secretKeyRef.Name == "" || secretKeyRef.Key == "" {
			log.FromContext(ctx).V(1).Info("Secret not initialized. Requeuing", "secret-name", secretKeyRef.Name, "secret-key", secretKeyRef.Key)
			return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
		}

		randomSecretReq := secret.PasswordRequest{
			Owner:    mxs,
			Metadata: mxs.Spec.InheritMetadata,
			Key: types.NamespacedName{
				Name:      secretKeyRef.Name,
				Namespace: mxs.Namespace,
			},
			SecretKey: secretKeyRef.Key,
			Generate:  secretKeyRef.Generate,
		}
		if _, err := r.SecretReconciler.ReconcilePassword(ctx, randomSecretReq); err != nil {
			return ctrl.Result{}, fmt.Errorf("error reconciling password: %v", err)
		}
	}

	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) reconcileServiceAccount(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	key := req.mxs.Spec.ServiceAccountKey(req.mxs.ObjectMeta)
	_, err := r.RBACReconciler.ReconcileServiceAccount(ctx, key, req.mxs, req.mxs.Spec.InheritMetadata)
	return ctrl.Result{}, err
}

func (r *MaxScaleReconciler) reconcileStatefulSet(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	var podAnnotations map[string]string
	var err error
	if req.mxs.IsTLSEnabled() {
		var err error
		podAnnotations, err = r.getTLSAnnotations(ctx, req.mxs)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("error getting TLS annotations: %v", err)
		}
	}

	key := client.ObjectKeyFromObject(req.mxs)
	desiredSts, err := r.Builder.BuildMaxscaleStatefulSet(req.mxs, key, podAnnotations)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error building StatefulSet: %v", err)
	}
	return ctrl.Result{}, r.StatefulSetReconciler.Reconcile(ctx, desiredSts)
}

func (r *MaxScaleReconciler) reconcilePodDisruptionBudget(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	mxs := req.mxs
	key := client.ObjectKeyFromObject(mxs)
	var minAvailable, maxUnavailable *intstr.IntOrString
	switch {
	case mxs.Spec.PodDisruptionBudget != nil:
		minAvailable = mxs.Spec.PodDisruptionBudget.MinAvailable
		maxUnavailable = mxs.Spec.PodDisruptionBudget.MaxUnavailable
	case mxs.Spec.Replicas > 1:
		defaultMinAvailable := intstr.FromString("50%")
		minAvailable = &defaultMinAvailable
	default:
		return ctrl.Result{}, r.PDBReconciler.DeleteControlled(ctx, key, mxs)
	}

	selectorLabels :=
		labels.NewLabelsBuilder().
			WithMaxScaleSelectorLabels(mxs).
			Build()
	opts := builder.PodDisruptionBudgetOpts{
		Metadata:       mxs.Spec.InheritMetadata,
		Key:            key,
		MinAvailable:   minAvailable,
		MaxUnavailable: maxUnavailable,
		SelectorLabels: selectorLabels,
	}
	desiredPDB, err := r.Builder.BuildPodDisruptionBudget(opts, mxs)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error building PodDisruptionBudget: %v", err)
	}
	return ctrl.Result{}, r.PDBReconciler.Reconcile(ctx, desiredPDB)
}

func (r *MaxScaleReconciler) reconcileService(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if err := r.reconcileInternalService(ctx, req.mxs); err != nil {
		return ctrl.Result{}, err
	}
	if err := r.reconcileKubernetesService(ctx, req.mxs); err != nil {
		return ctrl.Result{}, err
	}
	return r.reconcileGuiKubernetesService(ctx, req.mxs)
}

func (r *MaxScaleReconciler) reconcileInternalService(ctx context.Context, maxscale *mariadbv1alpha1.MaxScale) error {
	key := maxscale.InternalServiceKey()
	selectorLabels :=
		labels.NewLabelsBuilder().
			WithMaxScaleSelectorLabels(maxscale).
			Build()

	opts := builder.ServiceOpts{
		ExtraMeta:      maxscale.Spec.InheritMetadata,
		Headless:       true,
		SelectorLabels: selectorLabels,
	}
	desiredSvc, err := r.Builder.BuildService(key, maxscale, opts)
	if err != nil {
		return fmt.Errorf("error building internal Service: %v", err)
	}
	return r.ServiceReconciler.Reconcile(ctx, desiredSvc)
}

func (r *MaxScaleReconciler) reconcileKubernetesService(ctx context.Context, maxscale *mariadbv1alpha1.MaxScale) error {
	key := client.ObjectKeyFromObject(maxscale)
	selectorLabelsBuilder :=
		labels.NewLabelsBuilder().
			WithMaxScaleSelectorLabels(maxscale)
	if maxscale.IsMaintenanceModeEnabled() {
		selectorLabelsBuilder = selectorLabelsBuilder.WithCordon(maxscale)
	}
	selectorLabels := selectorLabelsBuilder.Build()

	ports := []corev1.ServicePort{
		{
			Name: "admin",
			Port: int32(maxscale.Spec.Admin.Port),
		},
	}
	for _, svc := range maxscale.Spec.Services {
		ports = append(ports, corev1.ServicePort{
			Name: svc.Listener.Name,
			Port: svc.Listener.Port,
		})
	}
	opts := builder.ServiceOpts{
		ExtraMeta:      maxscale.Spec.InheritMetadata,
		Ports:          ports,
		SelectorLabels: selectorLabels,
	}
	if maxscale.Spec.KubernetesService != nil {
		opts.ServiceTemplate = *maxscale.Spec.KubernetesService
	}

	desiredSvc, err := r.Builder.BuildService(key, maxscale, opts)
	if err != nil {
		return fmt.Errorf("error building Service: %v", err)
	}
	return r.ServiceReconciler.Reconcile(ctx, desiredSvc)
}

func (r *MaxScaleReconciler) reconcileGuiKubernetesService(ctx context.Context, maxscale *mariadbv1alpha1.MaxScale) (ctrl.Result, error) {
	if !ptr.Deref(maxscale.Spec.Admin.GuiEnabled, false) {
		return ctrl.Result{}, nil
	}
	podIndex, err := r.firstMaxScaleReadyPodIndex(ctx, maxscale)
	if err != nil {
		log.FromContext(ctx).V(1).Info("Unable to find ready Pod for GUI Service. Requeuing...", "err", err)
		return ctrl.Result{RequeueAfter: 3 * time.Second}, nil
	}

	selectorLabels :=
		labels.NewLabelsBuilder().
			WithMaxScaleSelectorLabels(maxscale).
			WithStatefulSetPod(maxscale.ObjectMeta, *podIndex).
			Build()
	ports := []corev1.ServicePort{
		{
			Name: "admin",
			Port: int32(maxscale.Spec.Admin.Port),
		},
	}
	opts := builder.ServiceOpts{
		ExtraMeta:      maxscale.Spec.InheritMetadata,
		Ports:          ports,
		SelectorLabels: selectorLabels,
	}
	if maxscale.Spec.GuiKubernetesService != nil {
		opts.ServiceTemplate = *maxscale.Spec.GuiKubernetesService
	}

	desiredSvc, err := r.Builder.BuildService(maxscale.GuiServiceKey(), maxscale, opts)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error building GUI Service: %v", err)
	}
	return ctrl.Result{}, r.ServiceReconciler.Reconcile(ctx, desiredSvc)
}

func (r *MaxScaleReconciler) firstMaxScaleReadyPodIndex(ctx context.Context, maxscale *mariadbv1alpha1.MaxScale) (*int, error) {
	list := corev1.PodList{}
	listOpts := &client.ListOptions{
		LabelSelector: klabels.SelectorFromSet(
			labels.NewLabelsBuilder().
				WithMaxScaleSelectorLabels(maxscale).
				Build(),
		),
		Namespace: maxscale.GetNamespace(),
	}
	if err := r.List(ctx, &list, listOpts); err != nil {
		return nil, fmt.Errorf("error listing Pods: %v", err)
	}
	if len(list.Items) == 0 {
		return nil, errors.New("no Pods were found")
	}

	sort.Slice(list.Items, func(i, j int) bool {
		return list.Items[i].Name < list.Items[j].Name
	})
	for _, p := range list.Items {
		if pod.PodReady(&p) {
			return stsobj.PodIndex(p.Name)
		}
	}
	return nil, errors.New("no ready Pods were found")
}

func (r *MaxScaleReconciler) ensureStatefulSetReady(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	var sts appsv1.StatefulSet
	if err := r.Get(ctx, client.ObjectKeyFromObject(req.mxs), &sts); err != nil {
		return ctrl.Result{}, err
	}
	if r.isStatefulSetReady(&sts, req.mxs) {
		return ctrl.Result{}, nil
	}
	log.FromContext(ctx).V(1).Info("StatefulSet not ready. Requeuing...")
	return ctrl.Result{RequeueAfter: 3 * time.Second}, nil
}

func (r *MaxScaleReconciler) isStatefulSetReady(sts *appsv1.StatefulSet, mxs *mariadbv1alpha1.MaxScale) bool {
	return sts.Status.ReadyReplicas == sts.Status.Replicas && sts.Status.ReadyReplicas == mxs.Spec.Replicas
}

type maxscaleAuthReconcileItem struct {
	key    types.NamespacedName
	user   builder.UserOpts
	grants []auth.GrantOpts
}

// authUsersExist reports whether every User CR that auth generation would create
// already exists. When it does, reconcileAuth has no remaining work of its own.
func (r *MaxScaleReconciler) authUsersExist(ctx context.Context, mxs *mariadbv1alpha1.MaxScale) (bool, error) {
	names := []string{
		mxs.Spec.Auth.ClientUsername,
		mxs.Spec.Auth.ServerUsername,
		mxs.Spec.Auth.MonitorUsername,
	}
	if mxs.Spec.Config.Sync != nil && mxs.Spec.Auth.SyncUsername != nil {
		names = append(names, *mxs.Spec.Auth.SyncUsername)
	}
	for _, name := range names {
		var user mariadbv1alpha1.User
		if err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: mxs.Namespace}, &user); err != nil {
			if apierrors.IsNotFound(err) {
				return false, nil
			}
			return false, err
		}
	}
	return true, nil
}

func (r *MaxScaleReconciler) reconcileAuth(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	mxs := req.mxs
	logger := log.FromContext(ctx).WithName("auth").V(1)

	// If servers are provided directly, we assume credentials have already been setup
	if mxs.Spec.MariaDBRef == nil {
		logger.Info("spec.servers provided manually. Skipping...")
		return ctrl.Result{}, nil
	}
	mariadb, err := r.RefResolver.MariaDB(ctx, mxs.Spec.MariaDBRef, mxs.Namespace)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting MariaDB: %v", err)
	}
	// Authentication has already been configured manually.
	if !ptr.Deref(mxs.Spec.Auth.Generate, false) {
		return ctrl.Result{}, nil
	}

	// This prevents:
	// - MaxScale and MariaDB provisioning from happening in parallel.
	// - Performing writes in mysql.user and  mysql.maxscale_config  (related to auth and monitor respectively)
	// before MariaDB is fully configured and restored.
	// - Provision MaxScale in the middle of a point-in-time restoration.
	// When the auth Users already exist (e.g. the MariaDB was recreated and is
	// bootstrapping from a PITR), skip the gate: reconciling them is a no-op here
	// and the SQL writes are gated separately by the SQL reconciler. Blocking here
	// would also prevent later phases, such as fencing servers in maintenance
	// while binlog replay is pending, from ever running.
	if mariadb.HasPendingHATopologyConfiguration() || mariadb.HasPendingBinlogReplay() {
		if auth, err := r.authUsersExist(ctx, mxs); err == nil && auth {
			return ctrl.Result{}, nil
		}
		logger.Info("Waiting for MariaDB to be fully configured and restored. Requeuing...")
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}

	clientKey := types.NamespacedName{
		Name:      mxs.Spec.Auth.ClientUsername,
		Namespace: mxs.Namespace,
	}
	serverKey := types.NamespacedName{
		Name:      mxs.Spec.Auth.ServerUsername,
		Namespace: mxs.Namespace,
	}
	monitorKey := types.NamespacedName{
		Name:      mxs.Spec.Auth.MonitorUsername,
		Namespace: mxs.Namespace,
	}

	items := []maxscaleAuthReconcileItem{
		{
			key: clientKey,
			user: builder.UserOpts{
				Name:                 mxs.Spec.Auth.ClientUsername,
				PasswordSecretKeyRef: &mxs.Spec.Auth.ClientPasswordSecretKeyRef.SecretKeySelector,
				MaxUserConnections:   mxs.Spec.Auth.ClientMaxConnections,
				Metadata:             mxs.Spec.InheritMetadata,
				MariaDBRef:           *mxs.Spec.MariaDBRef,
			},
			grants: []auth.GrantOpts{
				{
					Key: clientKey,
					GrantOpts: builder.GrantOpts{
						Privileges: []string{
							"SELECT",
							"INSERT",
							"UPDATE",
							"DELETE",
						},
						Database:    "*",
						Table:       "*",
						Username:    mxs.Spec.Auth.ClientUsername,
						Host:        "%",
						GrantOption: false,
						Metadata:    mxs.Spec.InheritMetadata,
						MariaDBRef:  *mxs.Spec.MariaDBRef,
					},
				},
			},
		},
		{
			key: serverKey,
			user: builder.UserOpts{
				Name:                 mxs.Spec.Auth.ServerUsername,
				PasswordSecretKeyRef: &mxs.Spec.Auth.ServerPasswordSecretKeyRef.SecretKeySelector,
				MaxUserConnections:   mxs.Spec.Auth.ServerMaxConnections,
				Metadata:             mxs.Spec.InheritMetadata,
				MariaDBRef:           *mxs.Spec.MariaDBRef,
			},
			grants: []auth.GrantOpts{
				{
					Key: types.NamespacedName{
						Name:      fmt.Sprintf("%s-mysql", serverKey.Name),
						Namespace: serverKey.Namespace,
					},
					GrantOpts: builder.GrantOpts{
						Privileges: []string{
							"SELECT",
						},
						Database:    "mysql",
						Table:       "*",
						Username:    mxs.Spec.Auth.ServerUsername,
						Host:        "%",
						GrantOption: false,
						Metadata:    mxs.Spec.InheritMetadata,
						MariaDBRef:  *mxs.Spec.MariaDBRef,
					},
				},
				{
					Key: types.NamespacedName{
						Name:      fmt.Sprintf("%s-databases", serverKey.Name),
						Namespace: serverKey.Namespace,
					},
					GrantOpts: builder.GrantOpts{
						Privileges: []string{
							"SHOW DATABASES",
						},
						Database:    "*",
						Table:       "*",
						Username:    mxs.Spec.Auth.ServerUsername,
						Host:        "%",
						GrantOption: false,
						Metadata:    mxs.Spec.InheritMetadata,
						MariaDBRef:  *mxs.Spec.MariaDBRef,
					},
				},
			},
		},
		{
			key: monitorKey,
			user: builder.UserOpts{
				Name:                 mxs.Spec.Auth.MonitorUsername,
				PasswordSecretKeyRef: &mxs.Spec.Auth.MonitorPasswordSecretKeyRef.SecretKeySelector,
				MaxUserConnections:   mxs.Spec.Auth.MonitorMaxConnections,
				Metadata:             mxs.Spec.InheritMetadata,
				MariaDBRef:           *mxs.Spec.MariaDBRef,
			},
			grants: monitorGrantOpts(monitorKey, mxs),
		},
	}
	if mxs.Spec.Config.Sync != nil && mxs.Spec.Auth.SyncUsername != nil && mxs.Spec.Auth.SyncPasswordSecretKeyRef != nil &&
		mxs.Spec.Auth.SyncMaxConnections != nil {
		syncKey := types.NamespacedName{
			Name:      *mxs.Spec.Auth.SyncUsername,
			Namespace: mxs.Namespace,
		}
		items = append(items, maxscaleAuthReconcileItem{
			key: syncKey,
			user: builder.UserOpts{
				Name:                 *mxs.Spec.Auth.SyncUsername,
				PasswordSecretKeyRef: &mxs.Spec.Auth.SyncPasswordSecretKeyRef.SecretKeySelector,
				MaxUserConnections:   *mxs.Spec.Auth.SyncMaxConnections,
				Metadata:             mxs.Spec.InheritMetadata,
				MariaDBRef:           *mxs.Spec.MariaDBRef,
			},
			grants: []auth.GrantOpts{
				{
					Key: syncKey,
					GrantOpts: builder.GrantOpts{
						Privileges: []string{
							"SELECT",
							"INSERT",
							"UPDATE",
							"CREATE",
							"DROP",
						},
						Database:    mxs.Spec.Config.Sync.Database,
						Table:       "maxscale_config",
						Username:    *mxs.Spec.Auth.SyncUsername,
						Host:        "%",
						GrantOption: false,
						Metadata:    mxs.Spec.InheritMetadata,
						MariaDBRef:  *mxs.Spec.MariaDBRef,
					},
				},
			},
		})
	}

	for _, item := range items {
		if result, err := r.AuthReconciler.ReconcileUserGrant(ctx, item.key, mxs, item.user, item.grants...); !result.IsZero() || err != nil {
			if err != nil {
				return ctrl.Result{}, fmt.Errorf("error reconciling %s user auth: %v", item.key.Name, err)
			}
			return result, err
		}
	}
	return ctrl.Result{}, nil
}

func monitorGrantOpts(key types.NamespacedName, mxs *mariadbv1alpha1.MaxScale) []auth.GrantOpts {
	if mxs.Spec.Monitor.Module == mariadbv1alpha1.MonitorModuleMariadb {
		return []auth.GrantOpts{
			{
				Key: key,
				GrantOpts: builder.GrantOpts{
					Privileges: []string{
						"BINLOG ADMIN",
						"CONNECTION ADMIN",
						"EVENT",
						"PROCESS",
						"PROCESS",
						"READ_ONLY ADMIN",
						"RELOAD",
						"REPLICA MONITOR",
						"REPLICATION CLIENT",
						"REPLICATION SLAVE ADMIN",
						"REPLICATION SLAVE",
						"SELECT",
						"SET USER",
						"SHOW DATABASES",
						"SLAVE MONITOR",
						"SUPER",
					},
					Database:    "*",
					Table:       "*",
					Username:    mxs.Spec.Auth.MonitorUsername,
					Host:        "%",
					GrantOption: false,
					Metadata:    mxs.Spec.InheritMetadata,
					MariaDBRef:  *mxs.Spec.MariaDBRef,
				},
			},
		}
	}
	return []auth.GrantOpts{
		{
			Key: key,
			GrantOpts: builder.GrantOpts{
				Privileges: []string{
					"SLAVE MONITOR",
				},
				Database:    "*",
				Table:       "*",
				Username:    mxs.Spec.Auth.MonitorUsername,
				Host:        "%",
				GrantOption: false,
				Metadata:    mxs.Spec.InheritMetadata,
				MariaDBRef:  *mxs.Spec.MariaDBRef,
			},
		},
	}
}

func (r *MaxScaleReconciler) reconcileAdmin(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	result, err := r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		if err := r.reconcileAdminInPod(ctx, req.mxs, podIndex, podName, client); err != nil {
			return ctrl.Result{}, fmt.Errorf("error reconciling API admin in Pod '%s': %v", podName, err)
		}
		return ctrl.Result{}, nil
	})
	if !result.IsZero() || err != nil {
		return result, err
	}
	return r.reconcileMetricsAdmin(ctx, req)
}

func (r *MaxScaleReconciler) reconcileAdminInPod(ctx context.Context, mxs *mariadbv1alpha1.MaxScale,
	podIndex int, podName string, client *mxsclient.Client) error {
	_, err := client.User.Get(ctx, mxs.Spec.Auth.AdminUsername)
	if err == nil {
		return nil
	}
	if !mxsclient.IsUnautorized(err) && !mxsclient.IsNotFound(err) {
		return fmt.Errorf("error getting admin user: %v", err)
	}
	log.FromContext(ctx).Info("Configuring admin in MaxScale Pod", "pod", podName)

	defaultClient, err := r.defaultClientWithPodIndex(ctx, mxs, podIndex)
	if err != nil {
		return fmt.Errorf("error getting MaxScale client: %v", err)
	}
	mxsApi := newMaxScaleAPI(mxs, defaultClient, r.RefResolver)

	password, err := r.RefResolver.SecretKeyRef(ctx, mxs.Spec.Auth.AdminPasswordSecretKeyRef.SecretKeySelector, mxs.Namespace)
	if err != nil {
		return fmt.Errorf("error getting admin password: %v", err)
	}
	if err := mxsApi.createAdminUser(ctx, mxs.Spec.Auth.AdminUsername, password); err != nil {
		return fmt.Errorf("error creating admin: %v", err)
	}
	if ptr.Deref(mxs.Spec.Auth.DeleteDefaultAdmin, false) {
		if err := defaultClient.User.DeleteDefaultAdmin(ctx); err != nil {
			return fmt.Errorf("error deleting default admin: %v", err)
		}
	}
	return nil
}

func (r *MaxScaleReconciler) reconcileMetricsAdmin(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if !req.mxs.AreMetricsEnabled() {
		return ctrl.Result{}, nil
	}
	return r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		if err := r.reconcileMetricsAdminInPod(ctx, req.mxs, client); err != nil {
			return ctrl.Result{}, fmt.Errorf("error reconciling metrics admin in Pod '%s': %v", podName, err)
		}
		return ctrl.Result{}, nil
	})
}

func (r *MaxScaleReconciler) reconcileMetricsAdminInPod(ctx context.Context, mxs *mariadbv1alpha1.MaxScale,
	client *mxsclient.Client) error {
	_, err := client.User.Get(ctx, mxs.Spec.Auth.MetricsUsername)
	if err == nil {
		return nil
	}
	mxsApi := newMaxScaleAPI(mxs, client, r.RefResolver)

	password, err := r.RefResolver.SecretKeyRef(ctx, mxs.Spec.Auth.MetricsPasswordSecretKeyRef.SecretKeySelector, mxs.Namespace)
	if err != nil {
		return fmt.Errorf("error getting metrics admin password: %v", err)
	}
	if err := mxsApi.createAdminUser(ctx, mxs.Spec.Auth.MetricsUsername, password); err != nil {
		return fmt.Errorf("error creating metrics admin: %v", err)
	}
	return nil
}

func (r *MaxScaleReconciler) reconcileInit(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	return r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		result, err := r.reconcileInitInPod(ctx, req.mxs, podName, client)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("error initializing Pod '%s': %v", podName, err)
		}
		return result, nil
	})
}

func (r *MaxScaleReconciler) reconcileInitInPod(ctx context.Context, mxs *mariadbv1alpha1.MaxScale,
	podName string, client *mxsclient.Client) (ctrl.Result, error) {
	shouldInitialize, err := r.shouldInitialize(ctx, mxs, client)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error checking initialization status: %v", err)
	}
	if !shouldInitialize {
		return ctrl.Result{}, nil
	}
	log.FromContext(ctx).Info("Initializing MaxScale Pod", "pod", podName)

	req := &requestMaxScale{
		mxs:    mxs,
		client: client,
	}
	logger := log.FromContext(ctx)
	reconcileFilters := func(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
		return r.reconcileFilters(ctx, req, logger)
	}
	reconcileServers := func(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
		return r.reconcileServers(ctx, req, logger)
	}
	reconcileMonitor := func(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
		return r.reconcileMonitor(ctx, req, logger)
	}
	reconcileServices := func(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
		return r.reconcileServices(ctx, req, logger)
	}
	reconcileListeners := func(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
		return r.reconcileListeners(ctx, req, logger)
	}

	reconcileFns := []reconcileFnMaxScale{
		reconcileServers,
		reconcileFilters,
		reconcileMonitor,
		reconcileServices,
		reconcileListeners,
	}
	for _, reconcileFn := range reconcileFns {
		if result, err := reconcileFn(ctx, req); !result.IsZero() || err != nil {
			return result, err
		}
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) shouldInitialize(ctx context.Context, mxs *mariadbv1alpha1.MaxScale,
	client *mxsclient.Client) (bool, error) {
	allExist, err := client.Server.AllExists(ctx, mxs.ServerIDs())
	if err != nil {
		return false, fmt.Errorf("error checking if all servers exist: %v", err)
	}
	if !allExist {
		return true, nil
	}
	allExist, err = client.Filter.AllExists(ctx, mxs.FilterIDs())
	if err != nil {
		return false, fmt.Errorf("error checking if all filters exist: %v", err)
	}
	if !allExist {
		return true, nil
	}
	allExist, err = client.Monitor.AllExists(ctx, []string{mxs.Spec.Monitor.Name})
	if err != nil {
		return false, fmt.Errorf("error checking if monitor exists: %v", err)
	}
	if !allExist {
		return true, nil
	}
	allExist, err = client.Service.AllExists(ctx, mxs.ServiceIDs())
	if err != nil {
		return false, fmt.Errorf("error checking if all services exist: %v", err)
	}
	if !allExist {
		return true, nil
	}
	allExist, err = client.Listener.AllExists(ctx, mxs.ListenerIDs())
	if err != nil {
		return false, fmt.Errorf("error checking if all listeners exist: %v", err)
	}
	if !allExist {
		return true, nil
	}
	return false, nil
}

func (r *MaxScaleReconciler) reconcileSync(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if !req.mxs.IsHAEnabled() {
		return ctrl.Result{}, nil
	}
	return r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		isSynced, err := r.reconcileSyncInPod(ctx, req.mxs, podName, client)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("error reconciling config sync in Pod '%s': %v", podName, err)
		}
		if !isSynced {
			return ctrl.Result{RequeueAfter: req.mxs.Spec.Config.Sync.Interval.Duration}, nil
		}
		return ctrl.Result{}, nil
	})
}

func (r *MaxScaleReconciler) reconcileSyncInPod(ctx context.Context, mxs *mariadbv1alpha1.MaxScale,
	podName string, client *mxsclient.Client) (bool, error) {
	mxsApi := newMaxScaleAPI(mxs, client, r.RefResolver)

	isSynced, err := mxsApi.isMaxScaleConfigSynced(ctx)
	if err != nil {
		return false, fmt.Errorf("error checking MaxScale config sync: %v", err)
	}
	if isSynced {
		return true, nil
	}
	log.FromContext(ctx).Info("Setting up config sync in MaxScale Pod", "pod", podName)

	return false, mxsApi.patchMaxScaleConfigSync(ctx)
}

func (r *MaxScaleReconciler) ensurePrimaryServer(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if req.mxs.Status.Servers == nil {
		return ctrl.Result{}, nil
	}
	if req.mxs.Status.GetPrimaryServer() != nil {
		return ctrl.Result{}, nil
	}
	log.FromContext(ctx).V(1).Info("No primary servers were found. Requeuing.")
	return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
}

func (r *MaxScaleReconciler) reconcileChangedFilters(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	filtersHash, err := hash.HashJSON(req.mxs.Spec.Filters)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error hashing spec.Filters: %v", err)
	}
	logger := log.FromContext(ctx)
	if filtersHash == req.mxs.Status.FiltersSpec {
		logger.V(1).Info("Filters spec did not change. Skipping reconciliation...")
		return ctrl.Result{}, nil
	}

	if result, err := r.reconcileFilters(ctx, req, logger); !result.IsZero() || err != nil {
		return result, err
	}

	return ctrl.Result{}, r.patchStatus(ctx, req.mxs, func(mss *mariadbv1alpha1.MaxScaleStatus) error {
		mss.FiltersSpec = filtersHash
		return nil
	})
}

func (r *MaxScaleReconciler) reconcileFilters(ctx context.Context, req *requestMaxScale, logger logr.Logger) (ctrl.Result, error) {
	if req.client == nil {
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	logger.Info("Reconciling filters")

	currentIdx := req.mxs.FilterIndex()
	previousIdx, err := req.client.Filter.ListIndex(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting filter index: %v", err)
	}
	diff := ds.Diff(currentIdx, previousIdx)

	if r.LogMaxScale {
		log.FromContext(ctx).V(1).Info(
			"Filter diff",
			"added", diff.Added,
			"deleted", diff.Deleted,
			"rest", diff.Rest,
		)
	}
	mxsApi := newMaxScaleAPI(req.mxs, req.client, r.RefResolver)

	for _, id := range diff.Added {
		filter, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting filter to add", "filter", id)
			continue
		}
		if err := mxsApi.createFilter(ctx, &filter); err != nil {
			return ctrl.Result{}, fmt.Errorf("error creating filter: %v", err)
		}
	}

	for _, id := range diff.Deleted {
		filter, err := ds.Get(previousIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting filter to delete", "filter", id)
			continue
		}
		if err := mxsApi.deleteFilter(ctx, filter.ID); err != nil {
			return ctrl.Result{}, fmt.Errorf("error deleting filter: %v", err)
		}
	}

	for _, id := range diff.Rest {
		filter, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting filter to patch", "filter", id)
			continue
		}
		if err := mxsApi.patchFilter(ctx, &filter); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching filter: %v", err)
		}
	}
	return ctrl.Result{}, err
}

func (r *MaxScaleReconciler) reconcileChangedServers(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	serversHash, err := r.serversHash(ctx, req)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error hashing servers: %v", err)
	}
	logger := log.FromContext(ctx)
	if serversHash == req.mxs.Status.ServersSpec {
		logger.V(1).Info("Servers spec did not change. Skipping reconciliation...")
		return ctrl.Result{}, nil
	}

	if result, err := r.reconcileServers(ctx, req, logger); !result.IsZero() || err != nil {
		return result, err
	}

	return ctrl.Result{}, r.patchStatus(ctx, req.mxs, func(mss *mariadbv1alpha1.MaxScaleStatus) error {
		mss.ServersSpec = serversHash
		return nil
	})
}

// serversHash hashes spec.servers together with the rendered server attributes, as some of them are derived
// from sources other than spec.servers (e.g. replication_custom_options from the MariaDB and spec.tls).
func (r *MaxScaleReconciler) serversHash(ctx context.Context, req *requestMaxScale) (string, error) {
	mxsApi := newMaxScaleAPI(req.mxs, req.client, r.RefResolver)
	attrs := make([]*mxsclient.ServerAttributes, len(req.mxs.Spec.Servers))
	for i, srv := range req.mxs.Spec.Servers {
		srvAttrs, err := mxsApi.serverAttributes(ctx, &srv)
		if err != nil {
			return "", fmt.Errorf("error getting server attributes: %v", err)
		}
		attrs[i] = srvAttrs
	}
	return hash.HashJSON(struct {
		Servers    []mariadbv1alpha1.MaxScaleServer `json:"servers"`
		Attributes []*mxsclient.ServerAttributes    `json:"attributes"`
	}{
		Servers:    req.mxs.Spec.Servers,
		Attributes: attrs,
	})
}

func (r *MaxScaleReconciler) reconcileServers(ctx context.Context, req *requestMaxScale, logger logr.Logger) (ctrl.Result, error) {
	if req.client == nil {
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	logger.Info("Reconciling servers")

	currentIdx := req.mxs.ServerIndex()
	previousIdx, err := req.client.Server.ListIndex(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting server index: %v", err)
	}
	diff := ds.Diff(currentIdx, previousIdx)

	if r.LogMaxScale {
		log.FromContext(ctx).V(1).Info(
			"Server diff",
			"added", diff.Added,
			"deleted", diff.Deleted,
			"rest", diff.Rest,
		)
	}
	mxsApi := newMaxScaleAPI(req.mxs, req.client, r.RefResolver)

	for _, id := range diff.Added {
		srv, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting server to add", "server", id)
			continue
		}
		if err := mxsApi.createServer(ctx, &srv); err != nil {
			return ctrl.Result{}, fmt.Errorf("error creating server: %v", err)
		}
		if err := mxsApi.updateServerState(ctx, &srv); err != nil {
			return ctrl.Result{}, fmt.Errorf("error updating server state: %v", err)
		}
	}

	for _, id := range diff.Deleted {
		srv, err := ds.Get(previousIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting server to delete", "server", id)
			continue
		}
		if err := mxsApi.deleteServer(ctx, srv.ID); err != nil {
			return ctrl.Result{}, fmt.Errorf("error deleting server: %v", err)
		}
	}

	for _, id := range diff.Rest {
		srv, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting server to patch", "server", id)
			continue
		}
		if err := mxsApi.patchServer(ctx, &srv); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching server: %v", err)
		}
		if err := mxsApi.updateServerState(ctx, &srv); err != nil {
			return ctrl.Result{}, fmt.Errorf("error updating server state: %v", err)
		}
	}
	return ctrl.Result{}, err
}

// desiredServerMaintenance returns the maintenance state a server should be in while
// binlog replay is pending: the explicit spec value when set, otherwise the pending state.
func desiredServerMaintenance(srv *mariadbv1alpha1.MaxScaleServer, pendingBinlogReplay bool) bool {
	if srv.Maintenance != nil {
		return *srv.Maintenance
	}
	return pendingBinlogReplay
}

// reconcilePendingBinlogReplayServerMaintenance fences MaxScale traffic while a binlog
// replay is pending on the related MariaDB. The readiness probes that drain the MariaDB
// Pods do not stop MaxScale, which reaches the Pods through the internal headless
// Service, so without a fence the router would keep accepting writes that advance
// GTIDs during the replay. Servers whose maintenance state was not explicitly specified
// (spec.servers[].maintenance unset) are put in maintenance while the replay is pending
// and taken out of maintenance once it completes; servers with an explicit maintenance
// value are left to that value. The primary server cannot be put in maintenance by
// MaxScale, so all services are additionally stopped while the replay is pending,
// which blocks new client connections. Galera is excluded: binlog replay is not
// supported there.
func (r *MaxScaleReconciler) reconcilePendingBinlogReplayServerMaintenance(ctx context.Context,
	req *requestMaxScale) (ctrl.Result, error) {
	if req.mxs.Spec.MariaDBRef == nil {
		return ctrl.Result{}, nil
	}
	mdb, err := r.getMariaDB(ctx, req)
	if err != nil {
		if apierrors.IsNotFound(err) {
			// The MariaDB is being deleted or recreated. Keep the current server
			// state; the next reconcile, once it exists again, applies the fence.
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}
	if mdb.IsGaleraEnabled() {
		return ctrl.Result{}, nil
	}
	if req.client == nil {
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	client := req.client

	pending := mdb.HasPendingBinlogReplay()
	previousIdx, err := client.Server.ListIndex(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting server index: %v", err)
	}
	currentIdx := req.mxs.ServerIndex()
	mxsApi := newMaxScaleAPI(req.mxs, client, r.RefResolver)

	for _, id := range ds.Keys(currentIdx) {
		srv, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting server to update maintenance state", "server", id)
			continue
		}
		desired := desiredServerMaintenance(&srv, pending)
		current, err := ds.Get(previousIdx, id)
		if err != nil {
			// The server does not exist in MaxScale yet; reconcileServers owns its
			// creation and initial state. Do not set maintenance on a missing server.
			continue
		}
		if mxsstate.InMaintenance(current.Attributes.State) == desired {
			continue
		}
		// MaxScale refuses to put the primary server in maintenance: a switchover
		// would be required first, which would move the replay write target. The
		// service fence below covers the primary; maintenance on the replicas
		// still prevents a failover from promoting one mid-replay.
		if desired && mxsstate.IsMaster(current.Attributes.State) {
			log.FromContext(ctx).V(1).Info("Skipping maintenance on primary server while binlog replay is pending; services are stopped instead",
				"server", id)
			continue
		}
		if err := mxsApi.updateServerStateForMaintenance(ctx, &srv, desired); err != nil {
			return ctrl.Result{}, fmt.Errorf("error updating server maintenance state: %v", err)
		}
		log.FromContext(ctx).Info("Updated server maintenance state for pending binlog replay",
			"server", id, "pending-binlog-replay", pending, "maintenance", desired)
	}

	if err := r.reconcilePendingBinlogReplayServices(ctx, req, pending); err != nil {
		return ctrl.Result{}, err
	}

	// While a replay is pending, keep polling: the MariaDB watch covers the common
	// completion transition, but a missed event must not leave servers fenced (or
	// unfenced) until the next periodic requeue.
	if pending {
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}
	return ctrl.Result{}, nil
}

// reconcilePendingBinlogReplayServices stops every MaxScale service while a binlog
// replay is pending and restarts the ones the user did not suspend once it completes.
// Server maintenance alone cannot fence the primary (MaxScale refuses maintenance on
// the master), and a stopped service accepts no new client connections, so writes
// through MaxScale cannot advance GTIDs during the replay.
func (r *MaxScaleReconciler) reconcilePendingBinlogReplayServices(ctx context.Context,
	req *requestMaxScale, pending bool) error {
	if len(req.mxs.Spec.Services) == 0 || req.podClientSet == nil {
		return nil
	}
	_, err := r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		mxsApi := newMaxScaleAPI(req.mxs, client, r.RefResolver)
		previousIdx, err := client.Service.ListIndex(ctx)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("error getting service index in Pod '%s': %v", podName, err)
		}
		for _, svc := range req.mxs.Spec.Services {
			current, err := ds.Get(previousIdx, svc.Name)
			if err != nil {
				// The service does not exist in MaxScale yet; reconcileServices
				// owns its creation and initial state.
				continue
			}
			desiredStopped := pending || svc.Suspend
			if mxsstate.IsStopped(current.Attributes.State) == desiredStopped {
				continue
			}
			if err := mxsApi.updateServiceStateForPendingBinlogReplay(ctx, &svc, desiredStopped); err != nil {
				return ctrl.Result{}, fmt.Errorf("error updating service state in Pod '%s': %v", podName, err)
			}
			log.FromContext(ctx).Info("Updated service state for pending binlog replay",
				"pod", podName, "service", svc.Name, "pending-binlog-replay", pending, "stopped", desiredStopped)
		}
		return ctrl.Result{}, nil
	})
	return err
}

func (r *MaxScaleReconciler) reconcileChangedMonitor(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	monitorHash, err := hash.HashJSON(req.mxs.Spec.Monitor)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error hashing spec.Monitor: %v", err)
	}
	logger := log.FromContext(ctx)
	if monitorHash == req.mxs.Status.MonitorSpec {
		logger.V(1).Info("Monitor spec did not change. Skipping reconciliation...")
		return ctrl.Result{}, nil
	}

	if result, err := r.reconcileMonitor(ctx, req, logger); !result.IsZero() || err != nil {
		return result, err
	}

	return ctrl.Result{}, r.patchStatus(ctx, req.mxs, func(mss *mariadbv1alpha1.MaxScaleStatus) error {
		mss.MonitorSpec = monitorHash
		return nil
	})
}

func (r *MaxScaleReconciler) reconcileMonitor(ctx context.Context, req *requestMaxScale, logger logr.Logger) (ctrl.Result, error) {
	if req.client == nil {
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	logger.Info("Reconciling monitor")
	mxsApi := newMaxScaleAPI(req.mxs, req.client, r.RefResolver)

	_, err := req.client.Monitor.Get(ctx, req.mxs.Spec.Monitor.Name)
	if err != nil {
		if !mxsclient.IsNotFound(err) {
			return ctrl.Result{}, fmt.Errorf("error getting monitor: %v", err)
		}

		rels, err := mxsApi.serverRelationships(ctx)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("error getting server relationships: %v", err)
		}
		if err := mxsApi.createMonitor(ctx, rels); err != nil {
			return ctrl.Result{}, fmt.Errorf("error creating monitor: %v", err)
		}
	} else {
		rels, err := mxsApi.serverRelationships(ctx)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("error getting server relationships: %v", err)
		}
		if err := mxsApi.patchMonitor(ctx, rels); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching monitor: %v", err)
		}
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) reconcileMonitorState(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if !r.SuspendEnabled {
		return ctrl.Result{}, nil
	}
	// MaxScale config sync does not handle object state, we need to update all Pods.
	return r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		mxsApi := newMaxScaleAPI(req.mxs, client, r.RefResolver)

		if err := mxsApi.updateMonitorState(ctx); err != nil {
			return ctrl.Result{}, fmt.Errorf("error updating monitor state: %v", err)
		}
		return ctrl.Result{}, nil
	})
}

// When adding new servers, we need to trigger the reconciliation of services for the new servers.
type servicesHash struct {
	Services []mariadbv1alpha1.MaxScaleService `json:"services,omitempty"`
	Servers  []mariadbv1alpha1.MaxScaleServer  `json:"servers,omitempty"`
}

func (r *MaxScaleReconciler) reconcileChangedServicesAndListeners(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	servicesHash, err := hash.HashJSON(servicesHash{
		Services: req.mxs.Spec.Services,
		Servers:  req.mxs.Spec.Servers,
	})
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error hashing spec.Services: %v", err)
	}
	logger := log.FromContext(ctx)
	if servicesHash == req.mxs.Status.ServicesSpec {
		logger.V(1).Info("Services spec did not change. Skipping reconciliation...")
		return ctrl.Result{}, nil
	}

	if result, err := r.reconcileServices(ctx, req, logger); !result.IsZero() || err != nil {
		return result, err
	}
	if result, err := r.reconcileListeners(ctx, req, logger); !result.IsZero() || err != nil {
		return result, err
	}

	return ctrl.Result{}, r.patchStatus(ctx, req.mxs, func(mss *mariadbv1alpha1.MaxScaleStatus) error {
		mss.ServicesSpec = servicesHash
		return nil
	})
}

func (r *MaxScaleReconciler) reconcileServices(ctx context.Context, req *requestMaxScale, logger logr.Logger) (ctrl.Result, error) {
	if req.client == nil {
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	logger.Info("Reconciling services")

	currentIdx := req.mxs.ServiceIndex()
	previousIdx, err := req.client.Service.ListIndex(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting service index: %v", err)
	}
	diff := ds.Diff(currentIdx, previousIdx)

	if r.LogMaxScale {
		log.FromContext(ctx).V(1).Info(
			"Service diff",
			"added", diff.Added,
			"deleted", diff.Deleted,
			"rest", diff.Rest,
		)
	}
	mxsApi := newMaxScaleAPI(req.mxs, req.client, r.RefResolver)

	serverRels, err := mxsApi.serverRelationships(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting server relationships: %v", err)
	}

	for _, id := range diff.Added {
		svc, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting service to add", "service", id)
			continue
		}
		if err := mxsApi.createService(ctx, &svc, mxsApi.withServiceFilters(serverRels, &svc)); err != nil {
			return ctrl.Result{}, fmt.Errorf("error creating service: %v", err)
		}
	}

	for _, id := range diff.Deleted {
		svc, err := ds.Get(previousIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting service to delete", "service", id)
			continue
		}
		if err := mxsApi.deleteService(ctx, svc.ID); err != nil {
			return ctrl.Result{}, fmt.Errorf("error deleting service: %v", err)
		}
	}

	for _, id := range diff.Rest {
		svc, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting service to patch", "service", id)
			continue
		}
		if err := mxsApi.patchService(ctx, &svc, mxsApi.withServiceFilters(serverRels, &svc)); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching service: %v", err)
		}
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) reconcileServiceState(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if !r.SuspendEnabled {
		return ctrl.Result{}, nil
	}
	// MaxScale config sync does not handle object state, we need to update all Pods.
	return r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		mxsApi := newMaxScaleAPI(req.mxs, client, r.RefResolver)

		for _, svc := range req.mxs.Spec.Services {
			if err := mxsApi.updateServiceState(ctx, &svc); err != nil {
				return ctrl.Result{}, fmt.Errorf("error updating service state: %v", err)
			}
		}
		return ctrl.Result{}, nil
	})
}

func (r *MaxScaleReconciler) reconcileListeners(ctx context.Context, req *requestMaxScale, logger logr.Logger) (ctrl.Result, error) {
	if req.client == nil {
		return ctrl.Result{RequeueAfter: 1 * time.Second}, nil
	}
	logger.Info("Reconciling listeners")

	currentIdx := req.mxs.ListenerIndex()
	previousIdx, err := req.client.Listener.ListIndex(ctx)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting listener index: %v", err)
	}
	diff := ds.Diff(currentIdx, previousIdx)

	if r.LogMaxScale {
		log.FromContext(ctx).V(1).Info(
			"Listener diff",
			"added", diff.Added,
			"deleted", diff.Deleted,
			"rest", diff.Rest,
		)
	}
	mxsApi := newMaxScaleAPI(req.mxs, req.client, r.RefResolver)

	for _, id := range diff.Added {
		listener, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting listener to add", "listener", id)
			continue
		}
		svc, err := req.mxs.ServiceForListener(id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting service for listener", "listener", id)
			continue
		}
		if err := mxsApi.createListener(ctx, &listener, mxsApi.serviceRelationships(svc)); err != nil {
			return ctrl.Result{}, fmt.Errorf("error creating listener: %v", err)
		}
	}

	for _, id := range diff.Deleted {
		listener, err := ds.Get(previousIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting listener to delete", "listener", id)
			continue
		}
		if err := mxsApi.deleteListener(ctx, listener.ID); err != nil {
			return ctrl.Result{}, fmt.Errorf("error ")
		}
	}

	for _, id := range diff.Rest {
		listener, err := ds.Get(currentIdx, id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting listener to patch", "listener", id)
			continue
		}
		svc, err := req.mxs.ServiceForListener(id)
		if err != nil {
			log.FromContext(ctx).Error(err, "error getting service for listener", "listener", id)
			continue
		}
		if err := mxsApi.patchListener(ctx, &listener, mxsApi.serviceRelationships(svc)); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching listener: %v", err)
		}
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) reconcileListenerState(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if !r.SuspendEnabled {
		return ctrl.Result{}, nil
	}
	// MaxScale config sync does not handle object state, we need to update all Pods.
	return r.forEachPod(req, func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error) {
		mxsApi := newMaxScaleAPI(req.mxs, client, r.RefResolver)

		for _, listener := range req.mxs.Listeners() {
			if err := mxsApi.updateListenerState(ctx, &listener); err != nil {
				return ctrl.Result{}, fmt.Errorf("error updating listener state: %v", err)
			}
		}
		return ctrl.Result{}, nil
	})
}

func (r *MaxScaleReconciler) reconcileSwitchover(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if req.mxs.Status.PrimaryServer == nil ||
		req.mxs.Spec.PrimaryServer == nil ||
		req.mxs.Spec.Monitor.Module != mariadbv1alpha1.MonitorModuleMariadb ||
		req.primaryClient == nil {
		return ctrl.Result{}, nil
	}
	logger := log.FromContext(ctx).WithName("switchover")
	primary := *req.mxs.Status.PrimaryServer
	newPrimary := *req.mxs.Spec.PrimaryServer

	if primary == newPrimary {
		if req.mxs.IsSwitchingPrimary() {
			if err := r.patchStatus(ctx, req.mxs, func(status *mariadbv1alpha1.MaxScaleStatus) error {
				condition.SetPrimarySwitched(&req.mxs.Status)
				return nil
			}); err != nil {
				return ctrl.Result{}, fmt.Errorf("error patching MaxScale status: %v", err)
			}

			logger.Info("Primary server switched")
			r.Recorder.Eventf(req.mxs, nil, corev1.EventTypeNormal, mariadbv1alpha1.ReasonPrimarySwitched, mariadbv1alpha1.ReasonPrimarySwitched,
				"Primary server switched to '%s'", primary)
		}

		if err := r.patch(ctx, req.mxs, func(mxs *mariadbv1alpha1.MaxScale) {
			mxs.Spec.PrimaryServer = nil
		}); err != nil {
			return ctrl.Result{}, fmt.Errorf("error patching MaxScale: %v", err)
		}
		return ctrl.Result{}, nil
	}
	logger.Info("Switching primary server", "primary", primary, "new-primary", newPrimary)
	r.Recorder.Eventf(req.mxs, nil, corev1.EventTypeNormal, mariadbv1alpha1.ReasonPrimarySwitching, mariadbv1alpha1.ReasonPrimarySwitching,
		"Switching primary server from '%s' to '%s'", primary, newPrimary)

	if err := r.patchStatus(ctx, req.mxs, func(status *mariadbv1alpha1.MaxScaleStatus) error {
		condition.SetPrimarySwitching(&req.mxs.Status, newPrimary)
		return nil
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("error patching MaxScale status: %v", err)
	}

	mxsApi := newMaxScaleAPI(req.mxs, req.primaryClient, r.RefResolver)
	if err := mxsApi.mariadbMonSwitchover(ctx, primary, newPrimary); err != nil {
		return ctrl.Result{}, fmt.Errorf("error requesting MariaDB monitor switchover: %v", err)
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) reconcileConnection(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	if req.mxs.Spec.Connection == nil {
		return ctrl.Result{}, nil
	}
	key := req.mxs.ConnectionKey()
	var existingConn mariadbv1alpha1.Connection
	if err := r.Get(ctx, key, &existingConn); err == nil {
		return ctrl.Result{}, nil
	}

	connOpts := builder.ConnectionOpts{
		Metadata:             req.mxs.Spec.InheritMetadata,
		MaxScale:             req.mxs,
		Key:                  key,
		Username:             req.mxs.Spec.Auth.ClientUsername,
		PasswordSecretKeyRef: &req.mxs.Spec.Auth.ClientPasswordSecretKeyRef.SecretKeySelector,
		Template:             req.mxs.Spec.Connection,
	}
	conn, err := r.Builder.BuildConnection(connOpts, req.mxs)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error building Connection: %v", err)
	}
	return ctrl.Result{}, r.Create(ctx, conn)
}

func (r *MaxScaleReconciler) setupClients(ctx context.Context, req *requestMaxScale) (ctrl.Result, error) {
	client, err := r.healthyClient(ctx, req.mxs)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("unable to get healthy Pod client: %v", err)
	}
	req.client = client

	primaryClient, err := r.primaryClient(ctx, req.mxs)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting primary client: %v", err)
	}
	req.primaryClient = primaryClient

	podClientSet, err := r.clientSetByPod(ctx, req.mxs)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("error getting Pod client set: %v", err)
	}
	req.podClientSet = podClientSet

	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) forEachPod(req *requestMaxScale,
	fn func(podIndex int, podName string, client *mxsclient.Client) (ctrl.Result, error)) (ctrl.Result, error) {
	if req.podClientSet == nil {
		return ctrl.Result{}, errors.New("podClientSet must be set in request")
	}

	for i := 0; i < int(req.mxs.Spec.Replicas); i++ {
		pod := stsobj.PodName(req.mxs.ObjectMeta, i)

		client, ok := req.podClientSet[pod]
		if !ok {
			return ctrl.Result{}, fmt.Errorf("MaxScale client for Pod '%s' not found", pod)
		}
		if result, err := fn(i, pod, client); !result.IsZero() || err != nil {
			return result, err
		}
	}
	return ctrl.Result{}, nil
}

func (r *MaxScaleReconciler) patch(ctx context.Context, maxscale *mariadbv1alpha1.MaxScale,
	patcher func(*mariadbv1alpha1.MaxScale)) error {
	patch := client.MergeFrom(maxscale.DeepCopy())
	patcher(maxscale)
	return r.Patch(ctx, maxscale, patch)
}

func (r *MaxScaleReconciler) requeueResult(ctx context.Context, mxs *mariadbv1alpha1.MaxScale) (ctrl.Result, error) {
	if mxs.Spec.RequeueInterval != nil {
		log.FromContext(ctx).V(1).Info("Requeuing MaxScale")
		return ctrl.Result{RequeueAfter: mxs.Spec.RequeueInterval.Duration}, nil
	}
	if r.RequeueInterval > 0 {
		log.FromContext(ctx).V(1).Info("Requeuing MaxScale")
		return ctrl.Result{RequeueAfter: r.RequeueInterval}, nil
	}
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *MaxScaleReconciler) SetupWithManager(ctx context.Context, mgr ctrl.Manager, opts controller.Options) error {
	builder := ctrl.NewControllerManagedBy(mgr).
		For(&mariadbv1alpha1.MaxScale{}).
		Owns(&mariadbv1alpha1.User{}).
		Owns(&mariadbv1alpha1.Grant{}).
		Owns(&mariadbv1alpha1.Connection{}).
		Owns(&corev1.Secret{}).
		Owns(&corev1.Service{}).
		Owns(&policyv1.PodDisruptionBudget{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&appsv1.Deployment{}).
		WithOptions(opts)

	if err := mariadbv1alpha1.IndexMaxScale(ctx, mgr, builder, r.Client); err != nil {
		return fmt.Errorf("error indexing MaxScale: %v", err)
	}

	return builder.Complete(r)
}
