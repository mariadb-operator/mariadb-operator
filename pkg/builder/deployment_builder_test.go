package builder

import (
	"reflect"
	"slices"
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	builderpki "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/pki"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/datastructures"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/metadata"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func TestExporterImagePullSecrets(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name:      "mariadb-metrics-image-pull-secrets",
		Namespace: "test",
	}

	tests := []struct {
		name            string
		mariadb         *mariadbv1alpha1.MariaDB
		wantPullSecrets []corev1.LocalObjectReference
	}{
		{
			name: "No Secrets",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			wantPullSecrets: nil,
		},
		{
			name: "Secrets in MariaDB",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
							{
								Name: "mariadb-registry",
							},
						},
					},
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			wantPullSecrets: []corev1.LocalObjectReference{
				{
					Name: "mariadb-registry",
				},
			},
		},
		{
			name: "Secrets in Exporter",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
								{
									Name: "exporter-registry",
								},
							},
						},
					},
				},
			},
			wantPullSecrets: []corev1.LocalObjectReference{
				{
					Name: "exporter-registry",
				},
			},
		},
		{
			name: "Secrets in MariaDB and Exporter",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
							{
								Name: "mariadb-registry",
							},
						},
					},
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
								{
									Name: "exporter-registry",
								},
							},
						},
					},
				},
			},
			wantPullSecrets: []corev1.LocalObjectReference{
				{
					Name: "mariadb-registry",
				},
				{
					Name: "exporter-registry",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := builder.BuildExporterDeployment(tt.mariadb, nil)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}
			if !reflect.DeepEqual(tt.wantPullSecrets, job.Spec.Template.Spec.ImagePullSecrets) {
				t.Errorf("unexpected ImagePullSecrets, want: %v  got: %v", tt.wantPullSecrets, job.Spec.Template.Spec.ImagePullSecrets)
			}
		})
	}
}

func TestExporterMaxScaleImagePullSecrets(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name:      "maxscale-metrics-image-pull-secrets",
		Namespace: "test",
	}

	tests := []struct {
		name            string
		maxscale        *mariadbv1alpha1.MaxScale
		wantPullSecrets []corev1.LocalObjectReference
	}{
		{
			name: "No Secrets",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
					},
				},
			},
			wantPullSecrets: nil,
		},
		{
			name: "Secrets in MaxScale",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
							{
								Name: "maxscale-registry",
							},
						},
					},
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
					},
				},
			},
			wantPullSecrets: []corev1.LocalObjectReference{
				{
					Name: "maxscale-registry",
				},
			},
		},
		{
			name: "Secrets in MaxScale",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
								{
									Name: "exporter-registry",
								},
							},
						},
					},
				},
			},
			wantPullSecrets: []corev1.LocalObjectReference{
				{
					Name: "exporter-registry",
				},
			},
		},
		{
			name: "Secrets in MariaDB and Exporter",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
							{
								Name: "maxscale-registry",
							},
						},
					},
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							ImagePullSecrets: []mariadbv1alpha1.LocalObjectReference{
								{
									Name: "exporter-registry",
								},
							},
						},
					},
				},
			},
			wantPullSecrets: []corev1.LocalObjectReference{
				{
					Name: "maxscale-registry",
				},
				{
					Name: "exporter-registry",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := builder.BuildMaxScaleExporterDeployment(tt.maxscale, nil)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}
			if !reflect.DeepEqual(tt.wantPullSecrets, job.Spec.Template.Spec.ImagePullSecrets) {
				t.Errorf("unexpected ImagePullSecrets, want: %v  got: %v", tt.wantPullSecrets, job.Spec.Template.Spec.ImagePullSecrets)
			}
		})
	}
}

func TestExporterResources(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name:      "mariadb-metrics-resources",
		Namespace: "test",
	}

	tests := []struct {
		name          string
		mariadb       *mariadbv1alpha1.MariaDB
		wantResources corev1.ResourceRequirements
	}{
		{
			name: "No Resources",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			wantResources: corev1.ResourceRequirements{},
		},
		{
			name: "Resources",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							Resources: &mariadbv1alpha1.ResourceRequirements{
								Requests: corev1.ResourceList{
									"cpu":    resource.MustParse("100m"),
									"memory": resource.MustParse("100Mi"),
								},
								Limits: corev1.ResourceList{
									"memory": resource.MustParse("100Mi"),
								},
							},
						},
					},
				},
			},
			wantResources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					"cpu":    resource.MustParse("100m"),
					"memory": resource.MustParse("100Mi"),
				},
				Limits: corev1.ResourceList{
					"memory": resource.MustParse("100Mi"),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := builder.BuildExporterDeployment(tt.mariadb, nil)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}
			resources := job.Spec.Template.Spec.Containers[0].Resources
			if !reflect.DeepEqual(tt.wantResources, resources) {
				t.Errorf("unexpected Resources, want: %v  got: %v", tt.wantResources, resources)
			}
		})
	}
}

func TestExporterSecurityContext(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name:      "mariadb-metrics-security-context",
		Namespace: "test",
	}

	tests := []struct {
		name                string
		mariadb             *mariadbv1alpha1.MariaDB
		wantSecurityContext *corev1.SecurityContext
	}{
		{
			name: "No SecurityContext",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			wantSecurityContext: nil,
		},
		{
			name: "SecurityContext",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							SecurityContext: &mariadbv1alpha1.SecurityContext{
								RunAsUser: ptr.To(int64(666)),
							},
						},
					},
				},
			},
			wantSecurityContext: &corev1.SecurityContext{
				RunAsUser: ptr.To(int64(666)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := builder.BuildExporterDeployment(tt.mariadb, nil)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}
			securityContext := job.Spec.Template.Spec.Containers[0].SecurityContext
			if !reflect.DeepEqual(tt.wantSecurityContext, securityContext) {
				t.Errorf("unexpected SecurityContext, want: %v  got: %v", tt.wantSecurityContext, securityContext)
			}
		})
	}
}

func TestExporterPodSecurityContext(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name:      "mariadb-metrics-pod-security-context",
		Namespace: "test",
	}

	tests := []struct {
		name                string
		mariadb             *mariadbv1alpha1.MariaDB
		wantSecurityContext *corev1.PodSecurityContext
	}{
		{
			name: "No PodSecurityContext",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			wantSecurityContext: nil,
		},
		{
			name: "PodSecurityContext",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							PodSecurityContext: &mariadbv1alpha1.PodSecurityContext{
								RunAsUser: ptr.To(int64(666)),
							},
						},
					},
				},
			},
			wantSecurityContext: &corev1.PodSecurityContext{
				RunAsUser: ptr.To(int64(666)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := builder.BuildExporterDeployment(tt.mariadb, nil)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}
			securityContext := job.Spec.Template.Spec.SecurityContext
			if !reflect.DeepEqual(tt.wantSecurityContext, securityContext) {
				t.Errorf("unexpected PodSecurityContext, want: %v  got: %v", tt.wantSecurityContext, securityContext)
			}
		})
	}
}

func TestExporterDeploymentMeta(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	mdbObjMeta := metav1.ObjectMeta{
		Name: "test",
	}
	tests := []struct {
		name           string
		mariadb        *mariadbv1alpha1.MariaDB
		podAnnotations map[string]string
		wantDeployMeta *mariadbv1alpha1.Metadata
		wantPodMeta    *mariadbv1alpha1.Metadata
	}{
		{
			name: "no meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: mdbObjMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			podAnnotations: nil,
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels:      map[string]string{},
				Annotations: map[string]string{},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
				},
				Annotations: map[string]string{},
			},
		},
		{
			name: "inherit meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: mdbObjMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"database.myorg.io": "mariadb",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
				},
			},
			podAnnotations: nil,
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"database.myorg.io": "mariadb",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
					"database.myorg.io":          "mariadb",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "pod meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: mdbObjMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							PodMetadata: &mariadbv1alpha1.Metadata{
								Labels: map[string]string{
									"database.myorg.io": "pod",
								},
								Annotations: map[string]string{
									"database.myorg.io": "pod",
								},
							},
						},
					},
				},
			},
			podAnnotations: map[string]string{
				metadata.ConfigAnnotation: "config-hash",
			},
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels:      map[string]string{},
				Annotations: map[string]string{},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
					"database.myorg.io":          "pod",
				},
				Annotations: map[string]string{
					"database.myorg.io":       "pod",
					metadata.ConfigAnnotation: "config-hash",
				},
			},
		},
		{
			name: "all",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: mdbObjMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"database.myorg.io": "mariadb",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							PodMetadata: &mariadbv1alpha1.Metadata{
								Labels: map[string]string{
									"database.myorg.io": "pod",
								},
								Annotations: map[string]string{
									"database.myorg.io": "pod",
								},
							},
						},
					},
				},
			},
			podAnnotations: map[string]string{
				metadata.ConfigAnnotation: "config-hash",
			},
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"database.myorg.io": "mariadb",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
					"database.myorg.io":          "pod",
				},
				Annotations: map[string]string{
					"database.myorg.io":       "pod",
					metadata.ConfigAnnotation: "config-hash",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deploy, err := builder.BuildExporterDeployment(tt.mariadb, tt.podAnnotations)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}
			assertObjectMeta(t, &deploy.ObjectMeta, tt.wantDeployMeta.Labels, tt.wantDeployMeta.Annotations)
			assertObjectMeta(t, &deploy.Spec.Template.ObjectMeta, tt.wantPodMeta.Labels, tt.wantPodMeta.Annotations)
		})
	}
}

func TestExporterMaxScaleDeploymentMeta(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	mxsObjMeta := metav1.ObjectMeta{
		Name: "test",
	}
	tests := []struct {
		name           string
		maxscale       *mariadbv1alpha1.MaxScale
		podAnnotations map[string]string
		wantDeployMeta *mariadbv1alpha1.Metadata
		wantPodMeta    *mariadbv1alpha1.Metadata
	}{
		{
			name: "no meta",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: mxsObjMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
					},
				},
			},
			podAnnotations: nil,
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels:      map[string]string{},
				Annotations: map[string]string{},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
				},
				Annotations: map[string]string{},
			},
		},
		{
			name: "inherit meta",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: mxsObjMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
					},
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"database.myorg.io": "mariadb",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
				},
			},
			podAnnotations: nil,
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"database.myorg.io": "mariadb",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
					"database.myorg.io":          "mariadb",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "pod meta",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: mxsObjMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							PodMetadata: &mariadbv1alpha1.Metadata{
								Labels: map[string]string{
									"database.myorg.io": "pod",
								},
								Annotations: map[string]string{
									"database.myorg.io": "pod",
								},
							},
						},
					},
				},
			},
			podAnnotations: map[string]string{
				metadata.ConfigAnnotation: "config-hash",
			},
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels:      map[string]string{},
				Annotations: map[string]string{},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
					"database.myorg.io":          "pod",
				},
				Annotations: map[string]string{
					"database.myorg.io":       "pod",
					metadata.ConfigAnnotation: "config-hash",
				},
			},
		},
		{
			name: "all",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: mxsObjMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"database.myorg.io": "mariadb",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
					Metrics: &mariadbv1alpha1.MaxScaleMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							PodMetadata: &mariadbv1alpha1.Metadata{
								Labels: map[string]string{
									"database.myorg.io": "pod",
								},
								Annotations: map[string]string{
									"database.myorg.io": "pod",
								},
							},
						},
					},
				},
			},
			podAnnotations: map[string]string{
				metadata.ConfigAnnotation: "config-hash",
			},
			wantDeployMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"database.myorg.io": "mariadb",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
			wantPodMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/instance": "test-metrics",
					"app.kubernetes.io/name":     "exporter",
					"database.myorg.io":          "pod",
				},
				Annotations: map[string]string{
					"database.myorg.io":       "pod",
					metadata.ConfigAnnotation: "config-hash",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deploy, err := builder.BuildMaxScaleExporterDeployment(tt.maxscale, tt.podAnnotations)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}
			assertObjectMeta(t, &deploy.ObjectMeta, tt.wantDeployMeta.Labels, tt.wantDeployMeta.Annotations)
			assertObjectMeta(t, &deploy.Spec.Template.ObjectMeta, tt.wantPodMeta.Labels, tt.wantPodMeta.Annotations)
		})
	}
}

func TestExporterVolumes(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	tests := []struct {
		name            string
		mariadb         *mariadbv1alpha1.MariaDB
		wantVolumeNames []string
	}{
		{
			name: "empty",
			mariadb: &mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			wantVolumeNames: []string{
				deployConfigVolume,
			},
		},
		{
			name: "TLS",
			mariadb: &mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
					TLS: &mariadbv1alpha1.TLS{
						Enabled: true,
					},
				},
			},
			wantVolumeNames: []string{
				deployConfigVolume,
				builderpki.PKIVolume,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deploy, err := builder.BuildExporterDeployment(tt.mariadb, nil)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}

			volumes := deploy.Spec.Template.Spec.Volumes
			volumeMounts := deploy.Spec.Template.Spec.Containers[0].VolumeMounts

			volumeIndex := datastructures.NewIndex(volumes, func(v corev1.Volume) string {
				return v.Name
			})
			volumeMountIndex := datastructures.NewIndex(volumeMounts, func(vm corev1.VolumeMount) string {
				return vm.Name
			})

			if !datastructures.AllExists(volumeIndex, tt.wantVolumeNames...) {
				t.Errorf("expecting all volumes %v to exist", tt.wantVolumeNames)
			}
			if !datastructures.AllExists(volumeMountIndex, tt.wantVolumeNames...) {
				t.Errorf("expecting all volumeMounts %v to exist", tt.wantVolumeNames)
			}
		})
	}
}

func TestExporterArgs(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name:      "mariadb-metrics-resources",
		Namespace: "test",
	}

	tests := []struct {
		name     string
		mariadb  *mariadbv1alpha1.MariaDB
		wantArgs []string
	}{
		{
			name: "Without args",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
					},
				},
			},
			wantArgs: []string{
				"--config.my-cnf=/etc/config/exporter.cnf",
			},
		},
		{
			name: "With args",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Metrics: &mariadbv1alpha1.MariadbMetrics{
						Enabled: true,
						Exporter: mariadbv1alpha1.Exporter{
							Args: []string{
								"--no-collect.auto_increment.columns",
								"--collect.sys.user_summary",
							},
						},
					},
				},
			},
			wantArgs: []string{
				"--config.my-cnf=/etc/config/exporter.cnf",
				"--no-collect.auto_increment.columns",
				"--collect.sys.user_summary",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deploy, err := builder.BuildExporterDeployment(tt.mariadb, nil)
			if err != nil {
				t.Fatalf("unexpected error building Deployment: %v", err)
			}

			args := deploy.Spec.Template.Spec.Containers[0].Args
			if !reflect.DeepEqual(tt.wantArgs, args) {
				t.Errorf("unexpected Args, want: %v got: %v", tt.wantArgs, args)
			}
		})
	}
}

func TestExporterTLS(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name:      "mariadb-metrics-tls",
		Namespace: "test",
	}
	newMariaDB := func(tls *mariadbv1alpha1.ExporterTLS) *mariadbv1alpha1.MariaDB {
		return &mariadbv1alpha1.MariaDB{
			ObjectMeta: objMeta,
			Spec: mariadbv1alpha1.MariaDBSpec{
				Metrics: &mariadbv1alpha1.MariadbMetrics{
					Enabled: true,
					Exporter: mariadbv1alpha1.Exporter{
						Port: 9104,
						TLS:  tls,
					},
				},
			},
		}
	}

	t.Run("disabled", func(t *testing.T) {
		deploy, err := builder.BuildExporterDeployment(newMariaDB(nil), nil)
		if err != nil {
			t.Fatalf("unexpected error building exporter Deployment: %v", err)
		}
		container := deploy.Spec.Template.Spec.Containers[0]
		for _, arg := range container.Args {
			if arg == "--web.config.file="+exporterConfigFile(ExporterWebConfigKey) {
				t.Errorf("unexpected web config arg: %v", container.Args)
			}
		}
		if got := container.LivenessProbe.HTTPGet.Scheme; got != "" {
			t.Errorf("expected default probe scheme, got %q", got)
		}
		for _, v := range deploy.Spec.Template.Spec.Volumes {
			if v.Name == exporterTLSVolume {
				t.Errorf("unexpected TLS volume: %v", v)
			}
		}
	})

	t.Run("enabled", func(t *testing.T) {
		mariadb := newMariaDB(&mariadbv1alpha1.ExporterTLS{
			ServerCertSecretRef: mariadbv1alpha1.LocalObjectReference{Name: "exporter-cert"},
		})
		deploy, err := builder.BuildExporterDeployment(mariadb, nil)
		if err != nil {
			t.Fatalf("unexpected error building exporter Deployment: %v", err)
		}
		podSpec := deploy.Spec.Template.Spec
		container := podSpec.Containers[0]

		wantArg := "--web.config.file=" + exporterConfigFile(ExporterWebConfigKey)
		if !slices.Contains(container.Args, wantArg) {
			t.Errorf("expected arg %q in %v", wantArg, container.Args)
		}
		for name, probe := range map[string]*corev1.Probe{"liveness": container.LivenessProbe, "readiness": container.ReadinessProbe} {
			if got := probe.HTTPGet.Scheme; got != corev1.URISchemeHTTPS {
				t.Errorf("expected %s probe scheme %q, got %q", name, corev1.URISchemeHTTPS, got)
			}
		}

		var volume *corev1.Volume
		for i := range podSpec.Volumes {
			if podSpec.Volumes[i].Name == exporterTLSVolume {
				volume = &podSpec.Volumes[i]
			}
		}
		if volume == nil || volume.Secret == nil || volume.Secret.SecretName != "exporter-cert" {
			t.Fatalf("expected TLS volume backed by Secret 'exporter-cert', got %v", volume)
		}
		var mounted bool
		for _, vm := range container.VolumeMounts {
			if vm.Name == exporterTLSVolume && vm.MountPath == exporterTLSMountPath && vm.ReadOnly {
				mounted = true
			}
		}
		if !mounted {
			t.Errorf("expected read-only TLS volume mount, got %v", container.VolumeMounts)
		}
	})
}
