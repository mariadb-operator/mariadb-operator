package builder

import (
	"fmt"
	"reflect"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	labels "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/labels"
	metadata "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/metadata"
	builderpki "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/pki"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/interfaces"
	kadapter "github.com/mariadb-operator/mariadb-operator/v26/pkg/kubernetes/adapter"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/pki"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/version"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type mariadbPodOpts struct {
	meta                         *mariadbv1alpha1.Metadata
	command                      []string
	args                         []string
	restartPolicy                *corev1.RestartPolicy
	resources                    *corev1.ResourceRequirements
	affinity                     *corev1.Affinity
	nodeSelector                 map[string]string
	pointInTimeRecovery          *mariadbv1alpha1.PointInTimeRecovery
	extraVolumes                 []corev1.Volume
	extraVolumeMounts            []corev1.VolumeMount
	includeMariadbResources      bool
	includeMariadbSelectorLabels bool
	includeDataPlane             bool
	includeInitContainers        bool
	includeSidecarContainers     bool
	includeGaleraConfig          bool
	includeServiceAccount        bool
	includePorts                 bool
	includeProbes                bool
	includeHAAnnotations         bool
	includeAffinity              bool
	includeLifecycle             bool
}

func newMariadbPodOpts(userOpts ...mariadbPodOpt) *mariadbPodOpts {
	opts := &mariadbPodOpts{
		includeMariadbResources:      true,
		includeMariadbSelectorLabels: true,
		includeDataPlane:             true,
		includeInitContainers:        true,
		includeSidecarContainers:     true,
		includeGaleraConfig:          true,
		includeServiceAccount:        true,
		includePorts:                 true,
		includeProbes:                true,
		includeHAAnnotations:         true,
		includeAffinity:              true,
	}
	for _, setOpt := range userOpts {
		setOpt(opts)
	}
	return opts
}

type mariadbPodOpt func(opts *mariadbPodOpts)

func withMeta(meta *mariadbv1alpha1.Metadata) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.meta = meta
	}
}

func withCommand(command []string) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.command = command
	}
}

func withArgs(args []string) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.args = args
	}
}

func withRestartPolicy(restartPolicy corev1.RestartPolicy) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.restartPolicy = &restartPolicy
	}
}

func withResources(resources *corev1.ResourceRequirements) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.resources = resources
	}
}

func withAffinity(affinity *corev1.Affinity) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.affinity = affinity
	}
}

func withAffinityEnabled(includeAffinity bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeAffinity = includeAffinity
	}
}

func withNodeSelector(nodeSelector map[string]string) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.nodeSelector = nodeSelector
	}
}

func withPointInTimeRecovery(pointInTimeRecovery *mariadbv1alpha1.PointInTimeRecovery) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.pointInTimeRecovery = pointInTimeRecovery
	}
}

func withExtraVolumes(volumes []corev1.Volume) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.extraVolumes = volumes
	}
}

func withExtraVolumeMounts(volumeMounts []corev1.VolumeMount) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.extraVolumeMounts = volumeMounts
	}
}

func withMariadbResources(includeMariadbResources bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeMariadbResources = includeMariadbResources
	}
}

func withMariadbSelectorLabels(includeMariadbSelectorLabels bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeMariadbSelectorLabels = includeMariadbSelectorLabels
	}
}

func withDataPlane(includeDataPlane bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeDataPlane = includeDataPlane
	}
}

func withInitContainers(includeInitContainers bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeInitContainers = includeInitContainers
	}
}

func withSidecarContainers(includeSicecarContainers bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeSidecarContainers = includeSicecarContainers
	}
}

func withGaleraConfig(includeGaleraConfig bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeGaleraConfig = includeGaleraConfig
	}
}

func withServiceAccount(includeServiceAccount bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeServiceAccount = includeServiceAccount
	}
}

func withPorts(includePorts bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includePorts = includePorts
	}
}

func withProbes(includeProbes bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeProbes = includeProbes
	}
}

func withHAAnnotations(includeHAAnnotations bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeHAAnnotations = includeHAAnnotations
	}
}

func withLifecycle(includeLifecycle bool) mariadbPodOpt {
	return func(opts *mariadbPodOpts) {
		opts.includeLifecycle = includeLifecycle
	}
}

func (b *Builder) mariadbPodTemplate(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) (*corev1.PodTemplateSpec, error) {
	containerOpts := []mariadbPodOpt{
		withLifecycle(true),
	}
	containerOpts = append(containerOpts, opts...)

	containers, err := b.mariadbContainers(mariadb, containerOpts...)
	if err != nil {
		return nil, fmt.Errorf("error building MariaDB containers: %v", err)
	}
	mariadbOpts := newMariadbPodOpts(opts...)

	objMetaBuilder :=
		metadata.NewMetadataBuilder(client.ObjectKeyFromObject(mariadb)).
			WithMetadata(mariadb.Spec.InheritMetadata).
			WithMetadata(mariadb.Spec.PodMetadata).
			WithMetadata(mariadbOpts.meta)
	if mariadbOpts.includeMariadbSelectorLabels {
		selectorLabels :=
			labels.NewLabelsBuilder().
				WithMariaDBSelectorLabels(mariadb).
				Build()
		objMetaBuilder = objMetaBuilder.WithLabels(selectorLabels)
	}
	if mariadbOpts.includeHAAnnotations {
		objMetaBuilder = objMetaBuilder.WithAnnotations(mariadbHAAnnotations(mariadb))
	}
	objMeta := objMetaBuilder.Build()

	initContainers, err := b.mariadbInitContainers(mariadb, opts...)
	if err != nil {
		return nil, err
	}
	volumes, err := mariadbVolumes(mariadb, opts...)
	if err != nil {
		return nil, err
	}
	securityContext, err := b.buildPodSecurityContextWithUserGroup(mariadb.Spec.PodSecurityContext, mysqlUser, mysqlGroup)
	if err != nil {
		return nil, err
	}

	return &corev1.PodTemplateSpec{
		ObjectMeta: objMeta,
		Spec: corev1.PodSpec{
			AutomountServiceAccountToken:  ptr.To(false),
			EnableServiceLinks:            mariadb.Spec.EnableServiceLinks,
			ServiceAccountName:            mariadbServiceAccount(mariadb, opts...),
			RestartPolicy:                 ptr.Deref(mariadbOpts.restartPolicy, corev1.RestartPolicyAlways),
			InitContainers:                initContainers,
			Containers:                    containers,
			ImagePullSecrets:              kadapter.ToKubernetesSlice(mariadb.Spec.ImagePullSecrets),
			Volumes:                       volumes,
			SecurityContext:               securityContext,
			Affinity:                      mariadbAffinity(mariadb, opts...),
			NodeSelector:                  mariadbNodeSelector(mariadb, opts...),
			Tolerations:                   mariadb.Spec.Tolerations,
			PriorityClassName:             ptr.Deref(mariadb.Spec.PriorityClassName, ""),
			TopologySpreadConstraints:     mariadbTopologySpreadConstraints(mariadb, opts...),
			TerminationGracePeriodSeconds: mariadb.Spec.TerminationGracePeriodSeconds,
		},
	}, nil
}

func (b *Builder) maxscalePodTemplate(mxs *mariadbv1alpha1.MaxScale, annotations map[string]string) (*corev1.PodTemplateSpec, error) {
	containers, err := b.maxscaleContainers(mxs, withLifecycle(true))
	if err != nil {
		return nil, err
	}

	selectorLabels :=
		labels.NewLabelsBuilder().
			WithMaxScaleSelectorLabels(mxs).
			Build()
	objMeta :=
		metadata.NewMetadataBuilder(client.ObjectKeyFromObject(mxs)).
			WithMetadata(mxs.Spec.InheritMetadata).
			WithMetadata(mxs.Spec.PodMetadata).
			WithAnnotations(annotations).
			WithLabels(selectorLabels).
			Build()

	user, group := maxscaleUserGroup(mxs.Spec.Image)
	securityContext, err := b.buildPodSecurityContextWithUserGroup(mxs.Spec.PodSecurityContext, user, group)
	if err != nil {
		return nil, err
	}
	affinity := ptr.Deref(mxs.Spec.Affinity, mariadbv1alpha1.AffinityConfig{}).Affinity

	return &corev1.PodTemplateSpec{
		ObjectMeta: objMeta,
		Spec: corev1.PodSpec{
			AutomountServiceAccountToken: ptr.To(false),
			EnableServiceLinks:           mxs.Spec.EnableServiceLinks,
			ServiceAccountName:           ptr.Deref(mxs.Spec.ServiceAccountName, mxs.Name),
			Containers:                   containers,
			ImagePullSecrets:             kadapter.ToKubernetesSlice(mxs.Spec.ImagePullSecrets),
			Volumes:                      maxscaleVolumes(mxs),
			SecurityContext:              securityContext,
			Affinity:                     ptr.To(affinity.ToKubernetesType()),
			NodeSelector:                 mxs.Spec.NodeSelector,
			Tolerations:                  mxs.Spec.Tolerations,
			PriorityClassName:            ptr.Deref(mxs.Spec.PriorityClassName, ""),
			TopologySpreadConstraints:    kadapter.ToKubernetesSlice(mxs.Spec.TopologySpreadConstraints),
		},
	}, nil
}

// maxscaleUserGroup returns the uid and gid of the 'maxscale' user in the given MaxScale image.
// MaxScale changed them in 23.08.6, so the version is inferred from the image to stay backwards
// compatible with older images. The legacy ids are used when the version cannot be inferred
// (e.g. an image pinned by digest), as they are the ones previous operator versions used.
func maxscaleUserGroup(image string) (int64, int64) {
	v, err := version.NewVersion(image)
	if err != nil {
		return maxscaleLegacyUser, maxscaleLegacyGroup
	}
	newUserGroup, err := v.GreaterThanOrEqual(maxscaleUserGroupVersion)
	if err != nil || !newUserGroup {
		return maxscaleLegacyUser, maxscaleLegacyGroup
	}
	return maxscaleUser, maxscaleGroup
}

func mariadbAffinity(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) *corev1.Affinity {
	mariadbOpts := newMariadbPodOpts(opts...)

	if !mariadbOpts.includeAffinity {
		return nil
	}
	if mariadbOpts.affinity != nil {
		return mariadbOpts.affinity
	}
	if mariadb.Spec.Affinity != nil {
		return ptr.To(mariadb.Spec.Affinity.ToKubernetesType())
	}
	return nil
}

func mariadbNodeSelector(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) map[string]string {
	mariadbOpts := newMariadbPodOpts(opts...)

	if mariadbOpts.nodeSelector != nil {
		return mariadbOpts.nodeSelector
	}
	return mariadb.Spec.NodeSelector
}

func mariadbTopologySpreadConstraints(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) []corev1.TopologySpreadConstraint {
	mariadbOpts := newMariadbPodOpts(opts...)

	if !mariadbOpts.includeAffinity {
		return nil
	}
	return kadapter.ToKubernetesSlice(mariadb.Spec.TopologySpreadConstraints)
}

func mariadbServiceAccount(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) string {
	mariadbOpts := newMariadbPodOpts(opts...)
	if !mariadbOpts.includeServiceAccount {
		return ""
	}
	return ptr.Deref(mariadb.Spec.ServiceAccountName, mariadb.Name)
}

func mariadbVolumes(mariadb *mariadbv1alpha1.MariaDB, opts ...mariadbPodOpt) ([]corev1.Volume, error) {
	mariadbOpts := newMariadbPodOpts(opts...)
	volumes := []corev1.Volume{
		mariadbConfigVolume(mariadb),
	}
	if mariadb.IsTLSEnabled() {
		tlsVolumes, _ := mariadbTLSVolumes(mariadb)
		volumes = append(volumes, tlsVolumes...)
	}
	if mariadbOpts.pointInTimeRecovery != nil {
		s3Volumes, _ := s3Volumes(mariadbOpts.pointInTimeRecovery.Spec.PointInTimeRecoveryStorage.S3)
		volumes = append(volumes, s3Volumes...)

		absVolumes, _ := absVolumes(mariadbOpts.pointInTimeRecovery.Spec.PointInTimeRecoveryStorage.AzureBlob)
		volumes = append(volumes, absVolumes...)
	}
	if mariadb.IsReplicationEnabled() {
		volumes = append(volumes, corev1.Volume{
			Name: MariadbConfigVolume,
			VolumeSource: corev1.VolumeSource{
				EmptyDir: &corev1.EmptyDirVolumeSource{},
			},
		})
	}

	if mariadb.IsHAEnabled() && mariadbOpts.includeDataPlane {
		_, agent, err := mariadb.GetDataPlaneAgent()
		if err != nil {
			return nil, fmt.Errorf("error getting data-plane agent: %v", err)
		}

		basicAuth := ptr.Deref(agent.BasicAuth, mariadbv1alpha1.BasicAuth{})
		if basicAuth.Enabled && !reflect.ValueOf(basicAuth.PasswordSecretKeyRef).IsZero() {
			volumes = append(volumes, corev1.Volume{
				Name: AgentAuthVolume,
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: basicAuth.PasswordSecretKeyRef.Name,
					},
				},
			})
		}

		if mariadbOpts.includeServiceAccount {
			serviceAccountVolume, _ := serviceAccountVolumes()
			volumes = append(volumes, serviceAccountVolume)
		}
	}

	if mariadb.IsEphemeralStorageEnabled() {
		volumes = append(volumes, corev1.Volume{
			Name: StorageVolume,
			VolumeSource: corev1.VolumeSource{
				EmptyDir: emptyDirVolumeSource(mariadb.Spec.Storage.EmptyDir),
			},
		})
	}
	if mariadb.Spec.Volumes != nil {
		volumes = append(volumes, kadapter.ToKubernetesSlice(mariadb.Spec.Volumes)...)
	}
	if mariadbOpts.extraVolumes != nil {
		volumes = append(volumes, mariadbOpts.extraVolumes...)
	}
	return volumes, nil
}

func emptyDirVolumeSource(emptyDir *mariadbv1alpha1.EmptyDirVolumeSource) *corev1.EmptyDirVolumeSource {
	return ptr.To(ptr.Deref(emptyDir, mariadbv1alpha1.EmptyDirVolumeSource{}).ToKubernetesType())
}

func mariadbConfigVolume(mariadb *mariadbv1alpha1.MariaDB) corev1.Volume {
	defaultConfigMapKeyRef := mariadb.DefaultConfigMapKeyRef()
	projections := []corev1.VolumeProjection{
		{
			ConfigMap: &corev1.ConfigMapProjection{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: defaultConfigMapKeyRef.Name,
				},
				Items: []corev1.KeyToPath{
					{
						Key:  defaultConfigMapKeyRef.Key,
						Path: defaultConfigMapKeyRef.Key,
					},
				},
			},
		},
	}
	if mariadb.Spec.MyCnfConfigMapKeyRef != nil {
		projections = append(projections, corev1.VolumeProjection{
			ConfigMap: &corev1.ConfigMapProjection{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: mariadb.Spec.MyCnfConfigMapKeyRef.Name,
				},
				Items: []corev1.KeyToPath{
					{
						Key:  mariadb.Spec.MyCnfConfigMapKeyRef.Key,
						Path: mariadb.Spec.MyCnfConfigMapKeyRef.Key,
					},
				},
			},
		})
	}
	if mariadb.IsTLSEnabled() {
		configMapKeyRef := mariadb.TLSConfigMapKeyRef()
		projections = append(projections, corev1.VolumeProjection{
			ConfigMap: &corev1.ConfigMapProjection{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: configMapKeyRef.Name,
				},
				Items: []corev1.KeyToPath{
					{
						Key:  configMapKeyRef.Key,
						Path: configMapKeyRef.Key,
					},
				},
			},
		})
	}
	return corev1.Volume{
		Name: ConfigVolume,
		VolumeSource: corev1.VolumeSource{
			Projected: &corev1.ProjectedVolumeSource{
				Sources: projections,
			},
		},
	}
}

func mariadbTLSVolumes(mariadb interfaces.TLSProvider) ([]corev1.Volume, []corev1.VolumeMount) {
	if !mariadb.IsTLSEnabled() {
		return nil, nil
	}
	return []corev1.Volume{
		{
			Name: builderpki.PKIVolume,
			VolumeSource: corev1.VolumeSource{
				Projected: &corev1.ProjectedVolumeSource{
					Sources: []corev1.VolumeProjection{
						{
							Secret: &corev1.SecretProjection{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: mariadb.TLSCABundleSecretKeyRef().Name,
								},
								Items: []corev1.KeyToPath{
									{
										Key:  pki.CACertKey,
										Path: pki.CACertKey,
									},
								},
							},
						},
						{
							Secret: &corev1.SecretProjection{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: mariadb.TLSClientCertSecretKey().Name,
								},
								Items: []corev1.KeyToPath{
									{
										Key:  pki.TLSCertKey,
										Path: builderpki.ClientCertKey,
									},
									{
										Key:  pki.TLSKeyKey,
										Path: builderpki.ClientKeyKey,
									},
								},
							},
						},
						{
							Secret: &corev1.SecretProjection{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: mariadb.TLSServerCertSecretKey().Name,
								},
								Items: []corev1.KeyToPath{
									{
										Key:  pki.TLSCertKey,
										Path: builderpki.ServerCertKey,
									},
									{
										Key:  pki.TLSKeyKey,
										Path: builderpki.ServerKeyKey,
									},
								},
							},
						},
					},
				},
			},
		},
	}, []corev1.VolumeMount{
		{
			Name:      builderpki.PKIVolume,
			MountPath: builderpki.PKIMountPath,
		},
	}
}

func maxscaleVolumes(maxscale *mariadbv1alpha1.MaxScale) []corev1.Volume {
	volumes := []corev1.Volume{
		{
			Name: ConfigVolume,
			VolumeSource: corev1.VolumeSource{
				Secret: &corev1.SecretVolumeSource{
					SecretName: maxscale.ConfigSecretKeyRef().Name,
				},
			},
		},
		{
			Name: RunVolume,
			VolumeSource: corev1.VolumeSource{
				EmptyDir: emptyDirVolumeSource(maxscale.Spec.Config.EmptyDir),
			},
		},
		{
			Name: LogVolume,
			VolumeSource: corev1.VolumeSource{
				EmptyDir: emptyDirVolumeSource(maxscale.Spec.Config.EmptyDir),
			},
		},
		{
			Name: CacheVolume,
			VolumeSource: corev1.VolumeSource{
				EmptyDir: emptyDirVolumeSource(maxscale.Spec.Config.EmptyDir),
			},
		},
	}
	if maxscale.IsTLSEnabled() {
		tlsVolumes, _ := maxscaleTLSVolumes(maxscale)
		volumes = append(volumes, tlsVolumes...)
	}
	if maxscale.Spec.Volumes != nil {
		volumes = append(volumes, kadapter.ToKubernetesSlice(maxscale.Spec.Volumes)...)
	}
	return volumes
}

func maxscaleTLSVolumes(mxs *mariadbv1alpha1.MaxScale) ([]corev1.Volume, []corev1.VolumeMount) {
	if !mxs.IsTLSEnabled() {
		return nil, nil
	}
	return []corev1.Volume{
		{
			Name: builderpki.PKIVolume,
			VolumeSource: corev1.VolumeSource{
				Projected: &corev1.ProjectedVolumeSource{
					Sources: []corev1.VolumeProjection{
						{
							Secret: &corev1.SecretProjection{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: mxs.TLSCABundleSecretKeyRef().Name,
								},
								Items: []corev1.KeyToPath{
									{
										Key:  pki.CACertKey,
										Path: pki.CACertKey,
									},
								},
							},
						},
						{
							Secret: &corev1.SecretProjection{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: mxs.TLSAdminCertSecretKey().Name,
								},
								Items: []corev1.KeyToPath{
									{
										Key:  pki.TLSCertKey,
										Path: builderpki.AdminCertKey,
									},
									{
										Key:  pki.TLSKeyKey,
										Path: builderpki.AdminKeyKey,
									},
								},
							},
						},
						{
							Secret: &corev1.SecretProjection{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: mxs.TLSListenerCertSecretKey().Name,
								},
								Items: []corev1.KeyToPath{
									{
										Key:  pki.TLSCertKey,
										Path: builderpki.ListenerCertKey,
									},
									{
										Key:  pki.TLSKeyKey,
										Path: builderpki.ListenerKeyKey,
									},
								},
							},
						},
						{
							Secret: &corev1.SecretProjection{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: mxs.TLSServerCertSecretKey().Name,
								},
								Items: []corev1.KeyToPath{
									{
										Key:  pki.TLSCertKey,
										Path: builderpki.ServerCertKey,
									},
									{
										Key:  pki.TLSKeyKey,
										Path: builderpki.ServerKeyKey,
									},
								},
							},
						},
					},
				},
			},
		},
	}, []corev1.VolumeMount{
		{
			Name:      builderpki.PKIVolume,
			MountPath: builderpki.PKIMountPath,
		},
	}
}

func s3Volumes(s3 *mariadbv1alpha1.S3) ([]corev1.Volume, []corev1.VolumeMount) {
	if s3 != nil && s3.TLS != nil && s3.TLS.Enabled && s3.TLS.CASecretKeyRef != nil {
		return []corev1.Volume{
			{
				Name: S3PKI,
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: s3.TLS.CASecretKeyRef.Name,
					},
				},
			},
		}, []corev1.VolumeMount{
			{
				Name:      S3PKI,
				MountPath: S3PKIMountPath,
			},
		}
	}
	return nil, nil
}

func absVolumes(abs *mariadbv1alpha1.AzureBlob) ([]corev1.Volume, []corev1.VolumeMount) {
	if abs != nil && abs.TLS != nil && abs.TLS.Enabled && abs.TLS.CASecretKeyRef != nil {
		return []corev1.Volume{
			{
				Name: ABSPKI,
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: abs.TLS.CASecretKeyRef.Name,
					},
				},
			},
		}, []corev1.VolumeMount{
			{
				Name:      ABSPKI,
				MountPath: ABSPKIMountPath,
			},
		}
	}
	return nil, nil
}

func serviceAccountVolumes() (corev1.Volume, corev1.VolumeMount) {
	return corev1.Volume{
		Name: ServiceAccountVolume,
		VolumeSource: corev1.VolumeSource{
			Projected: &corev1.ProjectedVolumeSource{
				Sources: []corev1.VolumeProjection{
					{
						ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
							Path: "token",
						},
					},
					{
						ConfigMap: &corev1.ConfigMapProjection{
							Items: []corev1.KeyToPath{
								{
									Key:  "ca.crt",
									Path: "ca.crt",
								},
							},
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "kube-root-ca.crt",
							},
						},
					},
					{
						DownwardAPI: &corev1.DownwardAPIProjection{
							Items: []corev1.DownwardAPIVolumeFile{
								{
									FieldRef: &corev1.ObjectFieldSelector{
										FieldPath: "metadata.namespace",
									},
									Path: "namespace",
								},
							},
						},
					},
				},
			},
		},
	}, corev1.VolumeMount{
		Name:      ServiceAccountVolume,
		MountPath: ServiceAccountMountPath,
	}
}
