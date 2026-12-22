package builder

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strconv"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	agentresources "github.com/mariadb-operator/mariadb-operator/v26/pkg/agent/resources"
	builderpki "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/pki"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/command"
	galeraresources "github.com/mariadb-operator/mariadb-operator/v26/pkg/controller/galera/resources"
	kadapter "github.com/mariadb-operator/mariadb-operator/v26/pkg/kubernetes/adapter"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
)

var (
	MariadbContainerName = "mariadb"
	MariadbPortName      = "mariadb"

	MaxScaleContainerName = "maxscale"
	MaxScaleAdminPortName = "admin"

	InitContainerName  = "init"
	AgentContainerName = "agent"

	S3AccessKeyId     = "AWS_ACCESS_KEY_ID"
	S3SecretAccessKey = "AWS_SECRET_ACCESS_KEY"
	S3SessionTokenKey = "AWS_SESSION_TOKEN"
	S3CAPath          = "MARIADB_OPERATOR_S3_CA_PATH"
	S3SSECCustomerKey = "MARIADB_OPERATOR_S3_SSEC_CUSTOMER_KEY"

	ABSStorageAccountKey  = "MARIADB_OPERATOR_ABS_STORAGE_ACCOUNT_KEY"
	ABSStorageAccountName = "MARIADB_OPERATOR_ABS_STORAGE_ACCOUNT_NAME"
	ABSCAPath             = "MARIADB_OPERATOR_ABS_CA_PATH"

	defaultProbe = corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			Exec: &corev1.ExecAction{
				Command: []string{
					"bash",
					"-c",
					"mariadb -u root -p\"${MARIADB_ROOT_PASSWORD}\" -e \"SELECT 1;\"",
				},
			},
		},
		InitialDelaySeconds: 20,
		TimeoutSeconds:      5,
		PeriodSeconds:       10,
	}
	defaultAgentProbe = func(agent *mariadbv1alpha1.Agent) *corev1.Probe {
		return &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{
				HTTPGet: &corev1.HTTPGetAction{
					Path: "/health",
					Port: intstr.FromInt(int(agent.ProbePort)),
				},
			},
		}
	}
)

func (b *Builder) mariadbContainers(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) ([]corev1.Container, error) {
	mariadbOpts := newMariadbPodOpts(opts...)
	mariadbContainer, err := b.buildContainerWithTemplate(
		mariadb.Spec.Image,
		mariadb.Spec.ImagePullPolicy,
		&mariadb.Spec.ContainerTemplate,
		opts...,
	)
	if err != nil {
		return nil, err
	}
	env, err := mariadbEnv(mariadb)
	if err != nil {
		return nil, err
	}
	volumeMounts, err := mariadbVolumeMounts(mariadb, opts...)
	if err != nil {
		return nil, err
	}

	mariadbContainer.Name = MariadbContainerName
	mariadbContainer.Env = env
	mariadbContainer.VolumeMounts = volumeMounts

	if mariadbOpts.includePorts {
		mariadbContainer.Ports = mariadbPorts(mariadb)
	}
	if mariadbOpts.includeProbes {
		startupProbe, err := mariadbStartupProbe(mariadb)
		if err != nil {
			return nil, err
		}
		mariadbContainer.StartupProbe = startupProbe

		livenessProbe, err := mariadbLivenessProbe(mariadb)
		if err != nil {
			return nil, err
		}
		mariadbContainer.LivenessProbe = livenessProbe

		readinessProbe, err := mariadbReadinessProbe(mariadb)
		if err != nil {
			return nil, err
		}
		mariadbContainer.ReadinessProbe = readinessProbe
	}

	if mariadbOpts.command != nil {
		mariadbContainer.Command = mariadbOpts.command
	}
	if mariadbOpts.args != nil {
		mariadbContainer.Args = mariadbOpts.args
	} else {
		mariadbContainer.Args = mariadbArgs(mariadb)
	}

	var containers []corev1.Container
	containers = append(containers, *mariadbContainer)

	if mariadbOpts.includeDataPlane {
		agentContainer, err := b.dataPlaneAgentContainer(mariadb, opts...)
		if err != nil {
			return nil, err
		}
		containers = append(containers, *agentContainer)
	}
	if mariadb.Spec.SidecarContainers != nil && mariadbOpts.includeSidecarContainers {
		for index, container := range mariadb.Spec.SidecarContainers {
			sidecarContainer, err := b.buildContainer(mariadb, &container)
			if err != nil {
				return nil, err
			}
			if sidecarContainer.Name == "" {
				sidecarContainer.Name = fmt.Sprintf("sidecar-%d", index)
			}
			containers = append(containers, *sidecarContainer)
		}
	}

	return containers, nil
}

func (b *Builder) maxscaleContainers(mxs *mariadbv1alpha1.MaxScale, opts ...mariadbPodOpt) ([]corev1.Container, error) {
	tpl := mxs.Spec.ContainerTemplate
	container, err := b.buildContainerWithTemplate(
		mxs.Spec.Image,
		mxs.Spec.ImagePullPolicy,
		&tpl,
		opts...,
	)
	if err != nil {
		return nil, err
	}
	// The Pod already runs as the 'maxscale' user via its securityContext, so '-U maxscale' is not
	// needed. MaxScale 23.08.6 and newer fail to start with it, as switching user requires root.
	command := command.NewCommand(
		[]string{
			"maxscale",
		},
		[]string{
			"--config",
			fmt.Sprintf("%s/%s", MaxscaleConfigMountPath, mxs.ConfigSecretKeyRef().Key),
			"-d",
			"-l",
			"stdout",
		},
	)

	container.Name = MaxScaleContainerName
	container.Command = command.Command
	if tpl.Command != nil {
		container.Command = tpl.Command
	}
	container.Args = command.Args
	if len(tpl.Args) > 0 {
		container.Args = tpl.Args
	}
	container.Ports = []corev1.ContainerPort{
		{
			Name:          MaxScaleAdminPortName,
			ContainerPort: int32(mxs.Spec.Admin.Port),
		},
	}
	container.VolumeMounts = maxscaleVolumeMounts(mxs)
	container.LivenessProbe = maxscaleProbe(mxs, mxs.Spec.LivenessProbe)
	container.ReadinessProbe = maxscaleProbe(mxs, mxs.Spec.ReadinessProbe)
	container.StartupProbe = maxscaleProbe(mxs, mxs.Spec.StartupProbe)

	containers := []corev1.Container{*container}
	for index, c := range mxs.Spec.SidecarContainers {
		sidecar := maxscaleSidecarContainer(&c)
		if sidecar.Name == "" {
			sidecar.Name = fmt.Sprintf("sidecar-%d", index)
		}
		containers = append(containers, sidecar)
	}
	return containers, nil
}

func maxscaleSidecarContainer(c *mariadbv1alpha1.Container) corev1.Container {
	container := corev1.Container{
		Name:            c.Name,
		Image:           c.Image,
		ImagePullPolicy: c.ImagePullPolicy,
		Command:         c.Command,
		Args:            c.Args,
		Env:             kadapter.ToKubernetesSlice(c.Env),
		VolumeMounts:    kadapter.ToKubernetesSlice(c.VolumeMounts),
	}
	if c.Resources != nil {
		container.Resources = c.Resources.ToKubernetesType()
	}
	return container
}

func (b *Builder) dataPlaneAgentContainer(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) (*corev1.Container, error) {
	mariadbOpts := newMariadbPodOpts(opts...)
	topology, agent, err := mariadb.GetDataPlaneAgent()
	if err != nil {
		return nil, err
	}

	container, err := b.buildContainerWithTemplate(
		agent.Image,
		agent.ImagePullPolicy,
		&agent.ContainerTemplate,
		withLifecycle(mariadbOpts.includeLifecycle),
	)
	if err != nil {
		return nil, err
	}
	env, err := mariadbEnv(mariadb)
	if err != nil {
		return nil, err
	}
	if mariadbOpts.pointInTimeRecovery != nil {
		env = append(env, s3Env(mariadbOpts.pointInTimeRecovery.Spec.PointInTimeRecoveryStorage.S3)...)
		env = append(env, absEnv(mariadbOpts.pointInTimeRecovery.Spec.PointInTimeRecoveryStorage.AzureBlob)...)
	}
	volumeMounts, err := mariadbVolumeMounts(mariadb, opts...)
	if err != nil {
		return nil, err
	}

	container.Name = AgentContainerName
	container.Ports = []corev1.ContainerPort{
		{
			Name:          agentresources.AgentPortName,
			ContainerPort: agent.Port,
		},
		{
			Name:          agentresources.AgentProbePortName,
			ContainerPort: agent.ProbePort,
		},
	}
	// Galera and replication share the generated MariaDB config dir ('/etc/mysql/mariadb.conf.d'), which is not mounted in the standalone topology.
	// In standalone always-present projected config volume ('/etc/mysql/conf.d') is used instead.
	configDir := galeraresources.GaleraConfigMountPath
	if *topology == mariadbv1alpha1.TopologyStandalone {
		configDir = ConfigMountPath
	}
	container.Args = func() []string {
		var args []string
		args = append(args, []string{
			"agent",
			string(*topology),
			fmt.Sprintf("--addr=:%d", agent.Port),
			fmt.Sprintf("--probe-addr=:%d", agent.ProbePort),
			fmt.Sprintf("--config-dir=%s", configDir),
			fmt.Sprintf("--state-dir=%s", MariadbStorageMountPath),
		}...)
		if agent.GracefulShutdownTimeout != nil {
			args = append(args, fmt.Sprintf("--graceful-shutdown-timeout=%s", agent.GracefulShutdownTimeout.Duration))
		}

		kubernetesAuth := ptr.Deref(agent.KubernetesAuth, mariadbv1alpha1.KubernetesAuth{})
		basicAuth := ptr.Deref(agent.BasicAuth, mariadbv1alpha1.BasicAuth{})

		if kubernetesAuth.Enabled {
			args = append(args, []string{
				"--kubernetes-auth",
				fmt.Sprintf("--kubernetes-trusted-name=%s", b.env.MariadbOperatorName),
				fmt.Sprintf("--kubernetes-trusted-namespace=%s", b.env.MariadbOperatorNamespace),
			}...)
		} else if basicAuth.Enabled && !reflect.ValueOf(basicAuth.PasswordSecretKeyRef).IsZero() {
			args = append(args, []string{
				"--basic-auth",
				fmt.Sprintf("--basic-auth-username=%s", basicAuth.Username),
				fmt.Sprintf("--basic-auth-password-path=%s", path.Join(AgentAuthVolumeMount, basicAuth.PasswordSecretKeyRef.Key)),
			}...)
		}

		if mariadbOpts.pointInTimeRecovery != nil {
			args = append(args, []string{
				"--binary-log-archival",
			}...)
		}

		args = append(args, container.Args...)
		return args
	}()
	container.Env = env
	container.VolumeMounts = volumeMounts
	container.LivenessProbe = func() *corev1.Probe {
		if container.LivenessProbe != nil {
			return container.LivenessProbe
		}
		return defaultAgentProbe(agent)
	}()
	container.ReadinessProbe = func() *corev1.Probe {
		if container.ReadinessProbe != nil {
			return container.ReadinessProbe
		}
		return defaultAgentProbe(agent)
	}()
	return container, nil
}

func (b *Builder) mariadbInitContainers(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) ([]corev1.Container, error) {
	mariadbOpts := newMariadbPodOpts(opts...)
	initContainers := []corev1.Container{}
	if mariadb.Spec.InitContainers != nil && mariadbOpts.includeInitContainers {
		for index, container := range mariadb.Spec.InitContainers {
			initContainer, err := b.buildContainer(mariadb, &container)
			if err != nil {
				return nil, err
			}
			if initContainer.Name == "" {
				initContainer.Name = fmt.Sprintf("init-%d", index)
			}
			initContainers = append(initContainers, *initContainer)
		}
	}
	if mariadb.IsHAEnabled() && mariadbOpts.includeDataPlane {
		dataPlaneInitContainer, err := b.dataPlaneInitContainer(mariadb)
		if err != nil {
			return nil, err
		}
		initContainers = append(initContainers, *dataPlaneInitContainer)
	}
	return initContainers, nil
}

func (b *Builder) dataPlaneInitContainer(mariadb *mariadbv1alpha1.MariaDB) (*corev1.Container, error) {
	topology, initContainer, err := mariadb.GetDataPlaneInitContainer()
	if err != nil {
		return nil, err
	}
	init := initContainer
	container, err := b.buildContainerWithTemplate(init.Image, init.ImagePullPolicy, &init.ContainerTemplate)
	if err != nil {
		return nil, err
	}
	env, err := mariadbEnv(mariadb)
	if err != nil {
		return nil, err
	}
	volumeMounts, err := mariadbVolumeMounts(mariadb)
	if err != nil {
		return nil, err
	}

	container.Name = InitContainerName
	container.Args = func() []string {
		args := container.Args
		args = append(args, []string{
			"init",
			string(*topology),
			fmt.Sprintf("--config-dir=%s", galeraresources.GaleraConfigMountPath),
			fmt.Sprintf("--state-dir=%s", MariadbStorageMountPath),
		}...)
		return args
	}()
	container.Env = env
	container.VolumeMounts = volumeMounts

	return container, nil
}

func (b *Builder) buildContainerWithTemplate(image string, pullPolicy corev1.PullPolicy, tpl *mariadbv1alpha1.ContainerTemplate,
	opts ...mariadbPodOpt) (*corev1.Container, error) {
	mariadbOpts := newMariadbPodOpts(opts...)

	sc, err := b.buildContainerSecurityContext(tpl.SecurityContext)
	if err != nil {
		return nil, err
	}

	container := corev1.Container{
		Image:           image,
		ImagePullPolicy: pullPolicy,
		Command:         tpl.Command,
		Args:            tpl.Args,
		Env:             kadapter.ToKubernetesSlice(tpl.Env),
		EnvFrom:         kadapter.ToKubernetesSlice(tpl.EnvFrom),
		VolumeMounts:    kadapter.ToKubernetesSlice(tpl.VolumeMounts),
		SecurityContext: sc,
	}
	if mariadbOpts.resources != nil {
		container.Resources = *mariadbOpts.resources
	} else if tpl.Resources != nil && mariadbOpts.includeMariadbResources {
		container.Resources = tpl.Resources.ToKubernetesType()
	}
	if tpl.Lifecycle != nil && mariadbOpts.includeLifecycle {
		container.Lifecycle = ptr.To(tpl.Lifecycle.ToKubernetesType())
	}
	return &container, nil
}

func (b *Builder) buildContainer(mdb *mariadbv1alpha1.MariaDB, mdbContainer *mariadbv1alpha1.Container) (*corev1.Container, error) {
	env, err := mariadbEnv(mdb)
	if err != nil {
		return nil, err
	}
	if mdbContainer.Env != nil {
		env = append(env, kadapter.ToKubernetesSlice(mdbContainer.Env)...)
	}
	volumeMounts, err := mariadbVolumeMounts(mdb)
	if err != nil {
		return nil, err
	}

	if mdbContainer.VolumeMounts != nil {
		volumeMounts = append(volumeMounts, kadapter.ToKubernetesSlice(mdbContainer.VolumeMounts)...)
	}

	container := corev1.Container{
		Name:            mdbContainer.Name,
		Image:           mdbContainer.Image,
		ImagePullPolicy: mdbContainer.ImagePullPolicy,
		Command:         mdbContainer.Command,
		Args:            mdbContainer.Args,
		Env:             env,
		VolumeMounts:    volumeMounts,
	}
	if mdbContainer.Resources != nil {
		container.Resources = mdbContainer.Resources.ToKubernetesType()
	}
	return &container, nil
}

func mariadbArgs(mariadb *mariadbv1alpha1.MariaDB) []string {
	var mariadbArgs []string
	if mariadb.Spec.Args != nil {
		mariadbArgs = append(mariadbArgs, mariadb.Spec.Args...)
	}

	// The standalone topology does not have binary logs enabled by default.
	// Galera and replication enable them via their respective configuration files when needed.
	if !mariadb.IsHAEnabled() && mariadb.IsPointInTimeRecoveryEnabled() {
		mariadbArgs = append(mariadbArgs,
			"--log-bin",
			fmt.Sprintf("--log-basename=%s", mariadb.Name),
		)
	}
	return mariadbArgs
}

func mariadbEnv(mariadb *mariadbv1alpha1.MariaDB) ([]corev1.EnvVar, error) {
	clusterName := os.Getenv("CLUSTER_NAME")
	if clusterName == "" {
		clusterName = "cluster.local"
	}

	env := []corev1.EnvVar{
		{
			Name:  "MYSQL_TCP_PORT",
			Value: strconv.Itoa(int(mariadb.Spec.Port)),
		},
		{
			Name:  "MARIADB_ROOT_HOST",
			Value: "%",
		},
		{
			Name:  "CLUSTER_NAME",
			Value: clusterName,
		},
		{
			Name: "POD_NAME",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.name",
				},
			},
		},
		{
			Name: "POD_NAMESPACE",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.namespace",
				},
			},
		},
		{
			Name: "POD_IP",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "status.podIP",
				},
			},
		},
		{
			Name:  "MARIADB_NAME",
			Value: mariadb.Name,
		},
	}

	if mariadb.IsTLSEnabled() {
		env = append(env, []corev1.EnvVar{
			{
				Name:  "TLS_ENABLED",
				Value: strconv.FormatBool(mariadb.IsTLSEnabled()),
			},
			{
				Name:  "TLS_CA_CERT_PATH",
				Value: builderpki.CACertPath,
			},
			{
				Name:  "TLS_SERVER_CERT_PATH",
				Value: builderpki.ServerCertPath,
			},
			{
				Name:  "TLS_SERVER_KEY_PATH",
				Value: builderpki.ServerKeyPath,
			},
			{
				Name:  "TLS_CLIENT_CERT_PATH",
				Value: builderpki.ClientCertPath,
			},
			{
				Name:  "TLS_CLIENT_KEY_PATH",
				Value: builderpki.ClientKeyPath,
			},
		}...)

		// By default, wsrep_sst_mariabackup.sh validates the client certificate commonName against the Pod IP.
		// This doesn't work with Kubernetes, we cannot issue a certificate for a specific IP, as Pod IPs are ephemeral and unpredictable.
		// Instead, we could configure wsrep_sst_mariabackup.sh to validate the certificate against the expected commonName:
		// See:
		// https://github.com/codership/mariadb-server/blob/16394f1aa1b4097f897b8ab01ea2064726cca059/scripts/wsrep_sst_common.sh#L1064
		// https://github.com/codership/mariadb-server/blob/16394f1aa1b4097f897b8ab01ea2064726cca059/scripts/wsrep_sst_mariabackup.sh#L407
		clientNames := mariadb.TLSClientNames()
		if mariadb.IsGaleraEnabled() && len(clientNames) > 0 {
			env = append(env, corev1.EnvVar{
				Name:  "WSREP_SST_OPT_REMOTE_AUTH",
				Value: fmt.Sprintf("%s:", clientNames[0]),
			})
		}
	}

	if mariadb.IsReplicationEnabled() {
		replEnv, err := mariadbReplEnv(mariadb)
		if err != nil {
			return nil, fmt.Errorf("error getting MariaDB replication environment: %v", err)
		}
		env = append(env, replEnv...)
	}

	if mariadb.IsRootPasswordEmpty() {
		env = append(env, corev1.EnvVar{
			Name:  "MARIADB_ALLOW_EMPTY_ROOT_PASSWORD",
			Value: "yes",
		})
	} else {
		env = append(env, corev1.EnvVar{
			Name: "MARIADB_ROOT_PASSWORD",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: ptr.To(mariadb.Spec.RootPasswordSecretKeyRef.ToKubernetesType()),
			},
		})
	}

	if mariadb.Spec.TimeZone == nil {
		env = append(env, corev1.EnvVar{
			Name:  "MYSQL_INITDB_SKIP_TZINFO",
			Value: "1",
		})
	}

	if ptr.Deref(mariadb.Spec.UpdateStrategy.MariaDBAutoUpgradeEnabled, false) {
		env = append(env, corev1.EnvVar{
			Name:  "MARIADB_AUTO_UPGRADE",
			Value: "true",
		})
	}

	if mariadb.Spec.Env != nil {
		idx := make(map[string]int, len(env))
		for i, envVar := range env {
			idx[envVar.Name] = i
		}
		for _, envVar := range mariadb.Spec.Env {
			if i, ok := idx[envVar.Name]; ok {
				env[i] = envVar.ToKubernetesType()
			} else {
				env = append(env, envVar.ToKubernetesType())
			}
		}
	}

	return env, nil
}

func mariadbReplEnv(mariadb *mariadbv1alpha1.MariaDB) ([]corev1.EnvVar, error) {
	if !mariadb.IsReplicationEnabled() {
		return nil, nil
	}
	env := []corev1.EnvVar{
		{
			Name:  "MARIADB_REPL_ENABLED",
			Value: fmt.Sprint(true),
		},
	}
	replication := ptr.Deref(mariadb.Spec.Replication, mariadbv1alpha1.Replication{})

	if replication.IsGtidStrictModeEnabled() {
		env = append(env, corev1.EnvVar{
			Name:  "MARIADB_REPL_GTID_STRICT_MODE",
			Value: fmt.Sprint(true),
		})
	}
	if replication.GtidDomainID != nil {
		env = append(env, corev1.EnvVar{
			Name:  "MARIADB_REPL_GTID_DOMAIN_ID",
			Value: strconv.Itoa(*replication.GtidDomainID),
		})
	}
	if replication.ServerIDStartIndex != nil {
		env = append(env, corev1.EnvVar{
			Name:  "MARIADB_REPL_SERVER_ID_START_INDEX",
			Value: strconv.Itoa(*replication.ServerIDStartIndex),
		})
	}
	if replication.IsSemiSyncEnabled() {
		env = append(env, corev1.EnvVar{
			Name:  "MARIADB_REPL_SEMI_SYNC_ENABLED",
			Value: fmt.Sprint(true),
		})
		if replication.SemiSyncAckTimeout != nil {
			env = append(env, corev1.EnvVar{
				Name:  "MARIADB_REPL_SEMI_SYNC_MASTER_TIMEOUT",
				Value: fmt.Sprint(replication.SemiSyncAckTimeout.Milliseconds()),
			})
		}
		if replication.SemiSyncWaitPoint != nil {
			waitPoint, err := replication.SemiSyncWaitPoint.MariaDBFormat()
			if err != nil {
				return nil, fmt.Errorf("error getting semi-synchronous replication wait point: %v", err)
			}
			env = append(env, corev1.EnvVar{
				Name:  "MARIADB_REPL_SEMI_SYNC_MASTER_WAIT_POINT",
				Value: waitPoint,
			})
		}
		if replication.SemiSyncWaitNoSlave != nil {
			env = append(env, corev1.EnvVar{
				Name:  "MARIADB_REPL_SEMI_SYNC_MASTER_WAIT_NO_SLAVE",
				Value: strconv.FormatBool(*replication.SemiSyncWaitNoSlave),
			})
		}
		// Only emitted when enabled, so that the Pod template of existing clusters is left untouched.
		if replication.IsSemiSyncBootAsReplicaEnabled() {
			env = append(env, corev1.EnvVar{
				Name:  "MARIADB_REPL_SEMI_SYNC_BOOT_AS_REPLICA",
				Value: fmt.Sprint(true),
			})
		}
	}
	if replication.SyncBinlog != nil {
		env = append(env, corev1.EnvVar{
			Name:  "MARIADB_REPL_SYNC_BINLOG",
			Value: fmt.Sprintf("%d", *replication.SyncBinlog),
		})
	}
	return env, nil
}

func s3Env(s3 *mariadbv1alpha1.S3) []corev1.EnvVar {
	if s3 == nil {
		return nil
	}
	var env []corev1.EnvVar
	if s3.AccessKeyIdSecretKeyRef != nil {
		env = append(env, corev1.EnvVar{
			Name: S3AccessKeyId,
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: ptr.To(s3.AccessKeyIdSecretKeyRef.ToKubernetesType()),
			},
		})
	}
	if s3.AccessKeyIdSecretKeyRef != nil {
		env = append(env, corev1.EnvVar{
			Name: S3SecretAccessKey,
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: ptr.To(s3.SecretAccessKeySecretKeyRef.ToKubernetesType()),
			},
		})
	}
	if s3.SessionTokenSecretKeyRef != nil {
		env = append(env, corev1.EnvVar{
			Name: S3SessionTokenKey,
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: ptr.To(s3.SessionTokenSecretKeyRef.ToKubernetesType()),
			},
		})
	}
	if s3.SSEC != nil {
		env = append(env, corev1.EnvVar{
			Name: S3SSECCustomerKey,
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: ptr.To(s3.SSEC.CustomerKeySecretKeyRef.ToKubernetesType()),
			},
		})
	}

	tls := ptr.Deref(s3.TLS, mariadbv1alpha1.TLSConfig{})
	if tls.Enabled && tls.CASecretKeyRef != nil {
		env = append(env, corev1.EnvVar{
			Name:  S3CAPath,
			Value: filepath.Join(S3PKIMountPath, s3.TLS.CASecretKeyRef.Key),
		})
	}
	return env
}

func absEnv(abs *mariadbv1alpha1.AzureBlob) []corev1.EnvVar {
	if abs == nil {
		return nil
	}
	var env []corev1.EnvVar
	if abs.StorageAccountKey != nil {
		env = append(env, corev1.EnvVar{
			Name: ABSStorageAccountKey,
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: ptr.To(abs.StorageAccountKey.ToKubernetesType()),
			},
		})
	}

	if abs.StorageAccountName != "" {
		env = append(env, corev1.EnvVar{
			Name:  ABSStorageAccountName,
			Value: abs.StorageAccountName,
		})
	}

	tls := ptr.Deref(abs.TLS, mariadbv1alpha1.TLSConfig{})
	if tls.Enabled && tls.CASecretKeyRef != nil {
		env = append(env, corev1.EnvVar{
			Name:  ABSCAPath,
			Value: filepath.Join(ABSPKIMountPath, abs.TLS.CASecretKeyRef.Key),
		})
	}
	return env
}

func mariadbStorageVolumeMount(mariadb *mariadbv1alpha1.MariaDB) corev1.VolumeMount {
	galera := ptr.Deref(mariadb.Spec.Galera, mariadbv1alpha1.Galera{})
	reuseStorageVolume := ptr.Deref(galera.Config.ReuseStorageVolume, false)

	storageVolumeMount := corev1.VolumeMount{
		Name:      StorageVolume,
		MountPath: MariadbStorageMountPath,
	}
	if mariadb.IsGaleraEnabled() && reuseStorageVolume {
		storageVolumeMount.SubPath = StorageVolume
	}
	return storageVolumeMount
}

func mariadbVolumeMounts(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) ([]corev1.VolumeMount, error) {
	mariadbOpts := newMariadbPodOpts(opts...)
	volumeMounts := []corev1.VolumeMount{
		{
			Name:      ConfigVolume,
			MountPath: ConfigMountPath,
		},
	}

	if mariadb.IsTLSEnabled() {
		_, tlsVolumeMounts := mariadbTLSVolumes(mariadb)
		volumeMounts = append(volumeMounts, tlsVolumeMounts...)
	}
	if mariadbOpts.pointInTimeRecovery != nil {
		_, s3VolumeMounts := s3Volumes(mariadbOpts.pointInTimeRecovery.Spec.PointInTimeRecoveryStorage.S3)
		volumeMounts = append(volumeMounts, s3VolumeMounts...)

		_, absVolumeMounts := absVolumes(mariadbOpts.pointInTimeRecovery.Spec.PointInTimeRecoveryStorage.AzureBlob)
		volumeMounts = append(volumeMounts, absVolumeMounts...)
	}

	volumeMounts = append(volumeMounts, mariadbStorageVolumeMount(mariadb))

	if mariadb.IsReplicationEnabled() {
		volumeMounts = append(volumeMounts, corev1.VolumeMount{
			Name:      MariadbConfigVolume,
			MountPath: MariadbConfigMountPath,
		})
	}
	if mariadbOpts.includeDataPlane {
		_, agent, err := mariadb.GetDataPlaneAgent()
		if err != nil {
			return nil, fmt.Errorf("error getting data-plane agent: %v", err)
		}

		basicAuth := ptr.Deref(agent.BasicAuth, mariadbv1alpha1.BasicAuth{})
		if basicAuth.Enabled && !reflect.ValueOf(agent.BasicAuth.PasswordSecretKeyRef).IsZero() {
			volumeMounts = append(volumeMounts, corev1.VolumeMount{
				Name:      AgentAuthVolume,
				MountPath: AgentAuthVolumeMount,
			})
		}

		if mariadbOpts.includeServiceAccount {
			_, serviceAccountVolumeMount := serviceAccountVolumes()
			volumeMounts = append(volumeMounts, serviceAccountVolumeMount)
		}
	}

	if mariadb.IsGaleraEnabled() && mariadbOpts.includeGaleraConfig {
		galeraConfigVolumeMount := corev1.VolumeMount{
			MountPath: galeraresources.GaleraConfigMountPath,
		}
		galera := ptr.Deref(mariadb.Spec.Galera, mariadbv1alpha1.Galera{})
		reuseStorageVolume := ptr.Deref(galera.Config.ReuseStorageVolume, false)

		if reuseStorageVolume {
			galeraConfigVolumeMount.Name = StorageVolume
			galeraConfigVolumeMount.SubPath = galeraresources.GaleraConfigVolume
		} else {
			galeraConfigVolumeMount.Name = galeraresources.GaleraConfigVolume
		}

		volumeMounts = append(volumeMounts, galeraConfigVolumeMount)
	}
	if mariadb.Spec.VolumeMounts != nil {
		volumeMounts = append(volumeMounts, kadapter.ToKubernetesSlice(mariadb.Spec.VolumeMounts)...)
	}
	if mariadbOpts.extraVolumeMounts != nil {
		volumeMounts = append(volumeMounts, mariadbOpts.extraVolumeMounts...)
	}
	return volumeMounts, nil
}

func maxscaleVolumeMounts(maxscale *mariadbv1alpha1.MaxScale) []corev1.VolumeMount {
	volumeMounts := []corev1.VolumeMount{
		{
			Name:      StorageVolume,
			MountPath: MaxscaleStorageMountPath,
		},
		{
			Name:      ConfigVolume,
			MountPath: MaxscaleConfigMountPath,
		},
		{
			Name:      RunVolume,
			MountPath: MaxScaleRunMountPath,
		},
		{
			Name:      LogVolume,
			MountPath: MaxScaleLogMountPath,
		},
		{
			Name:      CacheVolume,
			MountPath: MaxScaleCacheMountPath,
		},
	}
	if maxscale.IsTLSEnabled() {
		_, tlsVolumeMounts := maxscaleTLSVolumes(maxscale)
		volumeMounts = append(volumeMounts, tlsVolumeMounts...)
	}
	if maxscale.Spec.VolumeMounts != nil {
		volumeMounts = append(volumeMounts, kadapter.ToKubernetesSlice(maxscale.Spec.VolumeMounts)...)
	}
	return volumeMounts
}

func mariadbPorts(mariadb *mariadbv1alpha1.MariaDB) []corev1.ContainerPort {
	ports := []corev1.ContainerPort{
		{
			Name:          MariadbPortName,
			ContainerPort: mariadb.Spec.Port,
		},
	}
	if mariadb.IsGaleraEnabled() {
		ports = append(ports, []corev1.ContainerPort{
			{
				Name:          galeraresources.GaleraClusterPortName,
				ContainerPort: galeraresources.GaleraClusterPort,
			},
			{
				Name:          galeraresources.GaleraISTPortName,
				ContainerPort: galeraresources.GaleraISTPort,
			},
			{
				Name:          galeraresources.GaleraSSTPortName,
				ContainerPort: galeraresources.GaleraSSTPort,
			},
		}...)
	}
	return ports
}

func mariadbLivenessProbe(mariadb *mariadbv1alpha1.MariaDB) (*corev1.Probe, error) {
	if mariadb.UseStandaloneProbes() || useUserDefinedProbe(mariadb, mariadb.Spec.LivenessProbe) {
		return mariadbProbe(mariadb, mariadb.Spec.LivenessProbe), nil
	}
	return mariadbAgentProbe(mariadb, "/liveness", mariadb.Spec.LivenessProbe)
}

func mariadbStartupProbe(mariadb *mariadbv1alpha1.MariaDB) (*corev1.Probe, error) {
	if mariadb.UseStandaloneProbes() || useUserDefinedProbe(mariadb, mariadb.Spec.StartupProbe) {
		return mariadbProbe(mariadb, mariadb.Spec.StartupProbe), nil
	}
	return mariadbAgentProbe(mariadb, "/liveness", mariadb.Spec.StartupProbe)
}

func mariadbReadinessProbe(mariadb *mariadbv1alpha1.MariaDB) (*corev1.Probe, error) {
	if useUserDefinedProbe(mariadb, mariadb.Spec.ReadinessProbe) {
		return mariadbProbe(mariadb, mariadb.Spec.ReadinessProbe), nil
	}
	return mariadbAgentProbe(mariadb, "/readiness", mariadb.Spec.ReadinessProbe)
}

// useUserDefinedProbe indicates whether the user-defined probe handler must be used instead of the agent probe.
// This applies to the standalone topology, where users may customize the probe handlers.
func useUserDefinedProbe(mariadb *mariadbv1alpha1.MariaDB, probe *mariadbv1alpha1.Probe) bool {
	return !mariadb.IsHAEnabled() && probe != nil && probe.ProbeHandler != (mariadbv1alpha1.ProbeHandler{})
}

func mariadbProbe(mariadb *mariadbv1alpha1.MariaDB, probe *mariadbv1alpha1.Probe) *corev1.Probe {
	if probe != nil && probe.ProbeHandler != (mariadbv1alpha1.ProbeHandler{}) {
		return ptr.To(probe.ToKubernetesType())
	}

	defaultProbe := defaultProbe.DeepCopy()
	if probe != nil {
		setProbeThresholds(defaultProbe, ptr.To(probe.ToKubernetesType()))
	}
	return defaultProbe
}

func mariadbAgentProbe(mariadb *mariadbv1alpha1.MariaDB, path string, probe *mariadbv1alpha1.Probe) (*corev1.Probe, error) {
	_, agent, err := mariadb.GetDataPlaneAgent()
	if err != nil {
		return nil, fmt.Errorf("error getting agent: %v", err)
	}
	agentProbe := corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			HTTPGet: &corev1.HTTPGetAction{
				Path: path,
				Port: intstr.FromInt(int(agent.ProbePort)),
			},
		},
		InitialDelaySeconds: 20,
		TimeoutSeconds:      5,
		PeriodSeconds:       10,
	}
	if probe != nil {
		setProbeThresholds(&agentProbe, ptr.To(probe.ToKubernetesType()))
	}
	return &agentProbe, nil
}

func maxscaleProbe(mxs *mariadbv1alpha1.MaxScale, probe *mariadbv1alpha1.Probe) *corev1.Probe {
	if probe != nil && probe.ProbeHandler != (mariadbv1alpha1.ProbeHandler{}) {
		return ptr.To(probe.ToKubernetesType())
	}
	mxsProbe := corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			TCPSocket: &corev1.TCPSocketAction{
				Port: intstr.FromInt(int(mxs.Spec.Admin.Port)),
			},
		},
		InitialDelaySeconds: 20,
		TimeoutSeconds:      5,
		PeriodSeconds:       10,
	}
	if probe != nil {
		setProbeThresholds(&mxsProbe, ptr.To(probe.ToKubernetesType()))
	}
	return &mxsProbe
}

func setProbeThresholds(source, target *corev1.Probe) {
	if target == nil {
		return
	}
	if target.InitialDelaySeconds > 0 {
		source.InitialDelaySeconds = target.InitialDelaySeconds
	}
	if target.TimeoutSeconds > 0 {
		source.TimeoutSeconds = target.TimeoutSeconds
	}
	if target.PeriodSeconds > 0 {
		source.PeriodSeconds = target.PeriodSeconds
	}
	if target.SuccessThreshold > 0 {
		source.SuccessThreshold = target.SuccessThreshold
	}
	if target.FailureThreshold > 0 {
		source.FailureThreshold = target.FailureThreshold
	}
}
