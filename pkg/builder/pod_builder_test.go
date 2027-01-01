package builder

import (
	"reflect"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/datastructures"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/discovery"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/metadata"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func TestMariadbPodMeta(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "mariadb-obj",
	}
	tests := []struct {
		name     string
		mariadb  *mariadbv1alpha1.MariaDB
		opts     []mariadbPodOpt
		wantMeta *mariadbv1alpha1.Metadata
	}{
		{
			name: "empty",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
			},
			opts: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
				},
				Annotations: map[string]string{},
			},
		},
		{
			name: "inherit meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"sidecar.istio.io/inject": "false",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
				},
			},
			opts: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "HA",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Galera: &mariadbv1alpha1.Galera{
						Enabled: true,
					},
				},
			},
			opts: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
				},
				Annotations: map[string]string{
					"k8s.mariadb.com/mariadb": "mariadb-obj",
					"k8s.mariadb.com/galera":  "",
				},
			},
		},
		{
			name: "Pod meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
							Annotations: map[string]string{
								"database.myorg.io": "mariadb",
							},
						},
					},
				},
			},
			opts: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "extra meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
			},
			opts: []mariadbPodOpt{
				withMeta(&mariadbv1alpha1.Metadata{
					Labels: map[string]string{
						"sidecar.istio.io/inject": "false",
					},
					Annotations: map[string]string{
						"database.myorg.io": "mariadb",
					},
				}),
			},
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "inherit and Pod meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
				},
			},
			opts: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "extra override Pod meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
				},
			},
			opts: []mariadbPodOpt{
				withMeta(&mariadbv1alpha1.Metadata{
					Labels: map[string]string{
						"sidecar.istio.io/inject": "true",
					},
				}),
			},
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "true",
				},
				Annotations: map[string]string{},
			},
		},
		{
			name: "Pod override inherit meta",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"sidecar.istio.io/inject": "true",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
				},
			},
			opts: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "without selector labels",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
				},
			},
			opts: []mariadbPodOpt{
				withMariadbSelectorLabels(false),
			},
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"sidecar.istio.io/inject": "false",
				},
				Annotations: map[string]string{},
			},
		},
		{
			name: "without HA annotations",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Galera: &mariadbv1alpha1.Galera{
						Enabled: true,
					},
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
							Annotations: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
				},
			},
			opts: []mariadbPodOpt{
				withHAAnnotations(false),
			},
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"sidecar.istio.io/inject": "false",
				},
			},
		},
		{
			name: "all",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
					Galera: &mariadbv1alpha1.Galera{
						Enabled: true,
					},
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
				},
			},
			opts: []mariadbPodOpt{
				withMeta(&mariadbv1alpha1.Metadata{
					Annotations: map[string]string{
						"sidecar.istio.io/inject": "false",
					},
				}),
			},
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "mariadb",
					"app.kubernetes.io/instance": "mariadb-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io":       "mariadb",
					"k8s.mariadb.com/mariadb": "mariadb-obj",
					"k8s.mariadb.com/galera":  "",
					"sidecar.istio.io/inject": "false",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.mariadbPodTemplate(tt.mariadb, tt.opts...)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}
			assertObjectMeta(t, &podTpl.ObjectMeta, tt.wantMeta.Labels, tt.wantMeta.Annotations)
		})
	}
}

func TestMaxScalePodMeta(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "maxscale-obj",
	}
	tests := []struct {
		name        string
		maxscale    *mariadbv1alpha1.MaxScale
		annotations map[string]string
		wantMeta    *mariadbv1alpha1.Metadata
	}{
		{
			name: "empty",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
			},
			annotations: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "maxscale",
					"app.kubernetes.io/instance": "maxscale-obj",
				},
				Annotations: map[string]string{},
			},
		},
		{
			name: "inherit meta",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"sidecar.istio.io/inject": "false",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
				},
			},
			annotations: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "maxscale",
					"app.kubernetes.io/instance": "maxscale-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "Pod meta",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
							Annotations: map[string]string{
								"database.myorg.io": "mariadb",
							},
						},
					},
				},
			},
			annotations: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "maxscale",
					"app.kubernetes.io/instance": "maxscale-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "annotations",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
			},
			annotations: map[string]string{
				metadata.TLSServerCertAnnotation: "cert",
			},
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "maxscale",
					"app.kubernetes.io/instance": "maxscale-obj",
				},
				Annotations: map[string]string{
					metadata.TLSServerCertAnnotation: "cert",
				},
			},
		},
		{
			name: "inherit and Pod meta",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
				},
			},
			annotations: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "maxscale",
					"app.kubernetes.io/instance": "maxscale-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "Pod override inherit meta",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"sidecar.istio.io/inject": "true",
						},
						Annotations: map[string]string{
							"database.myorg.io": "mariadb",
						},
					},
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
						},
					},
				},
			},
			annotations: nil,
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "maxscale",
					"app.kubernetes.io/instance": "maxscale-obj",
					"sidecar.istio.io/inject":    "false",
				},
				Annotations: map[string]string{
					"database.myorg.io": "mariadb",
				},
			},
		},
		{
			name: "all",
			maxscale: &mariadbv1alpha1.MaxScale{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MaxScaleSpec{
					InheritMetadata: &mariadbv1alpha1.Metadata{
						Labels: map[string]string{
							"k8s.mariadb.com": "test",
						},
						Annotations: map[string]string{
							"k8s.mariadb.com": "test",
						},
					},
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						PodMetadata: &mariadbv1alpha1.Metadata{
							Labels: map[string]string{
								"sidecar.istio.io/inject": "false",
							},
							Annotations: map[string]string{
								"database.myorg.io": "mariadb",
							},
						},
					},
				},
			},
			annotations: map[string]string{
				metadata.TLSServerCertAnnotation: "cert",
			},
			wantMeta: &mariadbv1alpha1.Metadata{
				Labels: map[string]string{
					"app.kubernetes.io/name":     "maxscale",
					"app.kubernetes.io/instance": "maxscale-obj",
					"sidecar.istio.io/inject":    "false",
					"k8s.mariadb.com":            "test",
				},
				Annotations: map[string]string{
					"k8s.mariadb.com":                "test",
					"database.myorg.io":              "mariadb",
					metadata.TLSServerCertAnnotation: "cert",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.maxscalePodTemplate(tt.maxscale, tt.annotations)
			if err != nil {
				t.Fatalf("unexpected error building MaxScale Pod template: %v", err)
			}

			assertObjectMeta(t, &podTpl.ObjectMeta, tt.wantMeta.Labels, tt.wantMeta.Annotations)
		})
	}
}

func TestMariadbPodBuilder(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	mariadb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-mariadb-builder",
		},
		Spec: mariadbv1alpha1.MariaDBSpec{
			Storage: mariadbv1alpha1.Storage{
				Size: ptr.To(resource.MustParse("300Mi")),
			},
		},
	}
	opts := []mariadbPodOpt{
		withResources(&corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				"cpu": resource.MustParse("100m"),
			},
		}),
	}

	podTpl, err := builder.mariadbPodTemplate(mariadb, opts...)
	if err != nil {
		t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
	}

	if reflect.ValueOf(podTpl.Spec.Containers[0].Resources).IsZero() {
		t.Error("expected resources to have been set")
	}

	if podTpl.Spec.SecurityContext == nil {
		t.Error("expected podSecurityContext to have been set")
	}
	sc := ptr.Deref(podTpl.Spec.SecurityContext, corev1.PodSecurityContext{})
	runAsUser := ptr.Deref(sc.RunAsUser, 0)
	if runAsUser != mysqlUser {
		t.Errorf("expected to run as mysql user, got user: %d", runAsUser)
	}
	runAsGroup := ptr.Deref(sc.RunAsGroup, 0)
	if runAsGroup != mysqlGroup {
		t.Errorf("expected to run as mysql group, got group: %d", runAsGroup)
	}
	fsGroup := ptr.Deref(sc.FSGroup, 0)
	if fsGroup != mysqlGroup {
		t.Errorf("expected to run as mysql fsGroup, got fsGroup: %d", fsGroup)
	}
}

func TestMariadbPodBuilderResources(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "test-mariadb-builder-resources",
	}
	tests := []struct {
		name          string
		mariadb       *mariadbv1alpha1.MariaDB
		opts          []mariadbPodOpt
		wantResources corev1.ResourceRequirements
	}{
		{
			name: "no resources",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
			},
			opts:          nil,
			wantResources: corev1.ResourceRequirements{},
		},
		{
			name: "mariadb resources",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					ContainerTemplate: mariadbv1alpha1.ContainerTemplate{
						Resources: &mariadbv1alpha1.ResourceRequirements{
							Requests: corev1.ResourceList{
								"cpu": resource.MustParse("300m"),
							},
						},
					},
				},
			},
			opts: nil,
			wantResources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					"cpu": resource.MustParse("300m"),
				},
			},
		},
		{
			name: "opt resources",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
			},
			opts: []mariadbPodOpt{
				withResources(&corev1.ResourceRequirements{
					Requests: corev1.ResourceList{
						"cpu": resource.MustParse("100m"),
					},
				}),
				withMariadbResources(false),
			},
			wantResources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					"cpu": resource.MustParse("100m"),
				},
			},
		},
		{
			name: "mariadb and opt resources",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					ContainerTemplate: mariadbv1alpha1.ContainerTemplate{
						Resources: &mariadbv1alpha1.ResourceRequirements{
							Requests: corev1.ResourceList{
								"cpu": resource.MustParse("300m"),
							},
						},
					},
				},
			},
			opts: []mariadbPodOpt{
				withResources(&corev1.ResourceRequirements{
					Requests: corev1.ResourceList{
						"cpu": resource.MustParse("100m"),
					},
				}),
				withMariadbResources(true),
			},
			wantResources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					"cpu": resource.MustParse("100m"),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.mariadbPodTemplate(tt.mariadb, tt.opts...)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}
			if len(podTpl.Spec.Containers) != 1 {
				t.Error("expecting to have one container")
			}
			resources := podTpl.Spec.Containers[0].Resources
			if !reflect.DeepEqual(resources, tt.wantResources) {
				t.Errorf("unexpected resources, got: %v, expected: %v", resources, tt.wantResources)
			}
		})
	}
}

func TestMariadbPodBuilderServiceAccount(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "test-mariadb-builder-serviceaccount",
	}
	tests := []struct {
		name               string
		mariadb            *mariadbv1alpha1.MariaDB
		opts               []mariadbPodOpt
		wantServiceAccount bool
	}{
		{
			name: "serviceaccount",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Galera: &mariadbv1alpha1.Galera{
						Enabled: true,
					},
				},
			},
			opts:               nil,
			wantServiceAccount: true,
		},
		{
			name: "no serviceaccount",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Galera: &mariadbv1alpha1.Galera{
						Enabled: true,
					},
				},
			},
			opts: []mariadbPodOpt{
				withServiceAccount(false),
			},
			wantServiceAccount: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.mariadbPodTemplate(tt.mariadb, tt.opts...)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}
			if len(podTpl.Spec.Containers) == 0 {
				t.Error("expecting to have containers")
			}

			container := podTpl.Spec.Containers[0]
			scName := podTpl.Spec.ServiceAccountName
			scVol := datastructures.Find(podTpl.Spec.Volumes, func(vol corev1.Volume) bool {
				return vol.Name == ServiceAccountVolume
			})
			scVolMount := datastructures.Find(container.VolumeMounts, func(volMount corev1.VolumeMount) bool {
				return volMount.Name == ServiceAccountVolume
			})

			if tt.wantServiceAccount {
				if scName != objMeta.Name {
					t.Error("expecting to have ServiceAccount")
				}
				if scVol == nil {
					t.Error("expecting to have ServiceAccount Volume")
				}
				if scVolMount == nil {
					t.Error("expecting to have ServiceAccount VolumeMount")
				}
			} else {
				if scName != "" {
					t.Error("expecting to NOT have ServiceAccount")
				}
				if scVol != nil {
					t.Error("expecting to NOT have ServiceAccount Volume")
				}
				if scVolMount != nil {
					t.Error("expecting to NOT have ServiceAccount VolumeMount")
				}
			}
		})
	}
}

func TestMariadbPodBuilderAffinity(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "test-mariadb-builder-affinity",
	}
	tests := []struct {
		name                          string
		mariadb                       *mariadbv1alpha1.MariaDB
		opts                          []mariadbPodOpt
		wantAffinity                  bool
		wantTopologySpreadConstraints bool
		wantNodeAffinity              bool
	}{
		{
			name: "no affinity",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			},
			opts:                          nil,
			wantAffinity:                  false,
			wantTopologySpreadConstraints: false,
			wantNodeAffinity:              false,
		},
		{
			name: "mariadb affinity",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						Affinity: &mariadbv1alpha1.AffinityConfig{
							AntiAffinityEnabled: ptr.To(true),
						},
					},
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			},
			opts:                          nil,
			wantAffinity:                  true,
			wantTopologySpreadConstraints: false,
			wantNodeAffinity:              false,
		},
		{
			name: "mariadb topologyspreadconstraints",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						TopologySpreadConstraints: []mariadbv1alpha1.TopologySpreadConstraint{
							{
								MaxSkew:     1,
								TopologyKey: "kubernetes.io/hostname",
							},
						},
					},
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			},
			opts:                          nil,
			wantAffinity:                  false,
			wantTopologySpreadConstraints: true,
			wantNodeAffinity:              false,
		},
		{
			name: "opt affinity",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			},
			opts: []mariadbPodOpt{
				withAffinity(&corev1.Affinity{}),
				withAffinityEnabled(true),
			},
			wantAffinity:                  true,
			wantTopologySpreadConstraints: false,
			wantNodeAffinity:              false,
		},
		{
			name: "mariadb and opt affinity",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						Affinity: &mariadbv1alpha1.AffinityConfig{
							AntiAffinityEnabled: ptr.To(true),
						},
						TopologySpreadConstraints: []mariadbv1alpha1.TopologySpreadConstraint{
							{
								MaxSkew:     1,
								TopologyKey: "kubernetes.io/hostname",
							},
						},
					},
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			},
			opts: []mariadbPodOpt{
				withAffinity(&corev1.Affinity{}),
				withAffinityEnabled(true),
			},
			wantAffinity:                  true,
			wantTopologySpreadConstraints: true,
			wantNodeAffinity:              false,
		},
		{
			name: "disable affinity",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						Affinity: &mariadbv1alpha1.AffinityConfig{
							AntiAffinityEnabled: ptr.To(true),
						},
						TopologySpreadConstraints: []mariadbv1alpha1.TopologySpreadConstraint{
							{
								MaxSkew:     1,
								TopologyKey: "kubernetes.io/hostname",
							},
						},
					},
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			},
			opts: []mariadbPodOpt{
				withAffinity(&corev1.Affinity{}),
				withAffinityEnabled(false),
			},
			wantAffinity:                  false,
			wantTopologySpreadConstraints: false,
			wantNodeAffinity:              false,
		},
		{
			name: "mariadb with node affinity",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						Affinity: &mariadbv1alpha1.AffinityConfig{
							Affinity: mariadbv1alpha1.Affinity{
								NodeAffinity: &mariadbv1alpha1.NodeAffinity{
									RequiredDuringSchedulingIgnoredDuringExecution: &mariadbv1alpha1.NodeSelector{
										NodeSelectorTerms: []mariadbv1alpha1.NodeSelectorTerm{
											{
												MatchExpressions: []mariadbv1alpha1.NodeSelectorRequirement{
													{
														Key:      "kubernetes.io/hostname",
														Operator: corev1.NodeSelectorOpIn,
														Values:   []string{"node1", "node2"},
													},
												},
											},
										},
									},
								},
							},
							AntiAffinityEnabled: nil,
						},
					},
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			},
			opts:                          nil,
			wantAffinity:                  true,
			wantTopologySpreadConstraints: false,
			wantNodeAffinity:              true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.mariadbPodTemplate(tt.mariadb, tt.opts...)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}
			if tt.wantAffinity && podTpl.Spec.Affinity == nil {
				t.Error("expected affinity to have been set")
			}
			if !tt.wantAffinity && podTpl.Spec.Affinity != nil {
				t.Error("expected affinity to not have been set")
			}

			if tt.wantTopologySpreadConstraints && podTpl.Spec.TopologySpreadConstraints == nil {
				t.Error("expected topologySpreadConstraints to have been set")
			}
			if !tt.wantTopologySpreadConstraints && podTpl.Spec.TopologySpreadConstraints != nil {
				t.Error("expected topologySpreadConstraints to not have been set")
			}

			if tt.wantNodeAffinity && podTpl.Spec.Affinity.NodeAffinity == nil {
				t.Error("expected node affinity to have been set")
			}
			if !tt.wantNodeAffinity && podTpl.Spec.Affinity != nil && podTpl.Spec.Affinity.NodeAffinity != nil {
				t.Error("expected node affinity to not have been set")
			}
		})
	}
}

func TestMariadbPodLifecycleOnlyFirst(t *testing.T) {
	builder := newDefaultTestBuilder(t)

	mariadb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-mariadb-lifecycle",
		},
		Spec: mariadbv1alpha1.MariaDBSpec{
			ContainerTemplate: mariadbv1alpha1.ContainerTemplate{
				Lifecycle: &mariadbv1alpha1.Lifecycle{
					PostStart: &mariadbv1alpha1.LifecycleHandler{
						Exec: &mariadbv1alpha1.ExecAction{
							Command: []string{"echo", "hello"},
						},
					},
				},
			},
			MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
				SidecarContainers: []mariadbv1alpha1.Container{
					{
						Image: "busybox",
						Command: []string{
							"sh",
							"-c",
							"sleep 1",
						},
					},
				},
			},
		},
	}

	podTpl, err := builder.mariadbPodTemplate(mariadb)
	if err != nil {
		t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
	}

	if len(podTpl.Spec.Containers) < 2 {
		t.Fatalf("expected at least two containers, got %d", len(podTpl.Spec.Containers))
	}

	if podTpl.Spec.Containers[0].Lifecycle == nil {
		t.Error("expected lifecycle on first container")
	}
	if podTpl.Spec.Containers[1].Lifecycle != nil {
		t.Error("did not expect lifecycle on second (sidecar) container")
	}
}

func TestMariadbPodAgentLifecycle(t *testing.T) {
	builder := newDefaultTestBuilder(t)

	lifecycle := &mariadbv1alpha1.Lifecycle{
		PreStop: &mariadbv1alpha1.LifecycleHandler{
			Exec: &mariadbv1alpha1.ExecAction{
				Command: []string{"sleep", "5"},
			},
		},
	}
	wantLifecycle := &corev1.Lifecycle{
		PreStop: &corev1.LifecycleHandler{
			Exec: &corev1.ExecAction{
				Command: []string{"sleep", "5"},
			},
		},
	}
	tests := []struct {
		name    string
		mariadb *mariadbv1alpha1.MariaDB
	}{
		{
			name: "replication",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{Name: "test-agent-lifecycle-repl"},
				Spec: mariadbv1alpha1.MariaDBSpec{
					Replication: &mariadbv1alpha1.Replication{
						Enabled: true,
						ReplicationSpec: mariadbv1alpha1.ReplicationSpec{
							Agent: mariadbv1alpha1.Agent{
								ContainerTemplate: mariadbv1alpha1.ContainerTemplate{Lifecycle: lifecycle},
							},
						},
					},
				},
			},
		},
		{
			name: "galera",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{Name: "test-agent-lifecycle-galera"},
				Spec: mariadbv1alpha1.MariaDBSpec{
					Galera: &mariadbv1alpha1.Galera{
						Enabled: true,
						GaleraSpec: mariadbv1alpha1.GaleraSpec{
							Agent: mariadbv1alpha1.Agent{
								ContainerTemplate: mariadbv1alpha1.ContainerTemplate{Lifecycle: lifecycle},
							},
						},
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.mariadbPodTemplate(tt.mariadb)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}
			var found bool
			for _, c := range podTpl.Spec.Containers {
				if c.Name != AgentContainerName {
					continue
				}
				found = true
				if !reflect.DeepEqual(c.Lifecycle, wantLifecycle) {
					t.Errorf("unexpected agent lifecycle, got: %v, want: %v", c.Lifecycle, wantLifecycle)
				}
			}
			if !found {
				t.Fatal("expected an agent container")
			}
		})
	}
}

func TestMaxScalePodLifecycleSingle(t *testing.T) {
	builder := newDefaultTestBuilder(t)

	mxs := &mariadbv1alpha1.MaxScale{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-maxscale-lifecycle",
		},
		Spec: mariadbv1alpha1.MaxScaleSpec{
			ContainerTemplate: mariadbv1alpha1.ContainerTemplate{
				Lifecycle: &mariadbv1alpha1.Lifecycle{
					PostStart: &mariadbv1alpha1.LifecycleHandler{
						Exec: &mariadbv1alpha1.ExecAction{
							Command: []string{"echo", "hello"},
						},
					},
				},
			},
		},
	}

	podTpl, err := builder.maxscalePodTemplate(mxs, nil)
	if err != nil {
		t.Fatalf("unexpected error building MaxScale Pod template: %v", err)
	}

	if len(podTpl.Spec.Containers) != 1 {
		t.Fatalf("expected one container, got %d", len(podTpl.Spec.Containers))
	}

	if podTpl.Spec.Containers[0].Lifecycle == nil {
		t.Error("expected lifecycle on maxscale container")
	}
}

func TestMariadbPodBuilderInitContainers(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "test-mariadb-builder-initcontainers",
	}
	tests := []struct {
		name               string
		mariadb            *mariadbv1alpha1.MariaDB
		wantInitContainers int
	}{
		{
			name: "no init containers",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Image: "mariadb:11.4.3",
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						InitContainers: nil,
					},
				},
			},
			wantInitContainers: 0,
		},
		{
			name: "init containers",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Image: "mariadb:11.4.3",
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						InitContainers: []mariadbv1alpha1.Container{
							{
								Image: "busybox:latest",
							},
							{
								Image: "busybox:latest",
							},
						},
					},
				},
			},
			wantInitContainers: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.mariadbPodTemplate(tt.mariadb)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}

			if len(podTpl.Spec.InitContainers) != tt.wantInitContainers {
				t.Errorf("unexpected number of init containers, got: %v, want: %v", len(podTpl.Spec.InitContainers), tt.wantInitContainers)
			}

			for _, container := range podTpl.Spec.InitContainers {
				if container.Image == "" {
					t.Error("expected container image to be set")
				}
				if container.Env == nil {
					t.Error("expected container env to be set")
				}
				if container.VolumeMounts == nil {
					t.Error("expected container VolumeMounts to be set")
				}
			}
		})
	}
}

func TestMariadbPodBuilderSidecarContainers(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "test-mariadb-builder-sidecarcontainers",
	}
	tests := []struct {
		name           string
		mariadb        *mariadbv1alpha1.MariaDB
		wantContainers int
	}{
		{
			name: "no sidecar containers",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Image: "mariadb:11.4.3",
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						SidecarContainers: nil,
					},
				},
			},
			wantContainers: 1,
		},
		{
			name: "sidecar containers",
			mariadb: &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					Image: "mariadb:11.4.3",
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						SidecarContainers: []mariadbv1alpha1.Container{
							{
								Image: "busybox:latest",
							},
							{
								Image: "busybox:latest",
							},
						},
					},
				},
			},
			wantContainers: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			podTpl, err := builder.mariadbPodTemplate(tt.mariadb)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}

			if len(podTpl.Spec.Containers) != tt.wantContainers {
				t.Errorf("unexpected number of containers, got: %v, want: %v", len(podTpl.Spec.Containers), tt.wantContainers)
			}

			for _, container := range podTpl.Spec.Containers {
				if container.Image == "" {
					t.Error("expected container image to be set")
				}
				if container.Env == nil {
					t.Error("expected container env to be set")
				}
				if container.VolumeMounts == nil {
					t.Error("expected container VolumeMounts to be set")
				}
			}
		})
	}
}

func TestMaxscalePodBuilder(t *testing.T) {
	d, err := discovery.NewFakeDiscovery()
	if err != nil {
		t.Fatalf("unexpected error getting discovery: %v", err)
	}
	builder := newTestBuilder(d)

	tests := []struct {
		name      string
		image     string
		wantUser  int64
		wantGroup int64
	}{
		{
			name:      "no image",
			image:     "",
			wantUser:  maxscaleLegacyUser,
			wantGroup: maxscaleLegacyGroup,
		},
		{
			name:      "image without version",
			image:     "mariadb/maxscale:latest",
			wantUser:  maxscaleLegacyUser,
			wantGroup: maxscaleLegacyGroup,
		},
		{
			name:      "image with digest",
			image:     "mariadb/maxscale@sha256:02171471b9431fd8b19aa150ed56f28ece316e13fe1fb5cda9d16c1601cee103",
			wantUser:  maxscaleLegacyUser,
			wantGroup: maxscaleLegacyGroup,
		},
		{
			name:      "legacy version",
			image:     "mariadb/maxscale:23.08.5",
			wantUser:  maxscaleLegacyUser,
			wantGroup: maxscaleLegacyGroup,
		},
		{
			name:      "first version with new user and group",
			image:     "mariadb/maxscale:23.08.6",
			wantUser:  maxscaleUser,
			wantGroup: maxscaleGroup,
		},
		{
			name:      "first version with new user and group and build suffix",
			image:     "mariadb/maxscale:23.08.6-1",
			wantUser:  maxscaleUser,
			wantGroup: maxscaleGroup,
		},
		{
			name:      "newer version",
			image:     "mariadb/maxscale:23.08.13-2",
			wantUser:  maxscaleUser,
			wantGroup: maxscaleGroup,
		},
		{
			name:      "newer minor version",
			image:     "mariadb/maxscale:24.02.6",
			wantUser:  maxscaleUser,
			wantGroup: maxscaleGroup,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mxs := &mariadbv1alpha1.MaxScale{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-maxscale-builder",
				},
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Image: tt.image,
				},
			}

			podTpl, err := builder.maxscalePodTemplate(mxs, nil)
			if err != nil {
				t.Fatalf("unexpected error building MaxScale Pod template: %v", err)
			}

			if podTpl.Spec.SecurityContext == nil {
				t.Fatal("expected podSecurityContext to have been set")
			}
			sc := ptr.Deref(podTpl.Spec.SecurityContext, corev1.PodSecurityContext{})
			runAsUser := ptr.Deref(sc.RunAsUser, 0)
			runAsGroup := ptr.Deref(sc.RunAsGroup, 0)
			fsGroup := ptr.Deref(sc.FSGroup, 0)

			if runAsUser != tt.wantUser {
				t.Errorf("unexpected maxscale user, got: %d, want: %d", runAsUser, tt.wantUser)
			}
			if runAsGroup != tt.wantGroup {
				t.Errorf("unexpected maxscale group, got: %d, want: %d", runAsGroup, tt.wantGroup)
			}
			if fsGroup != tt.wantGroup {
				t.Errorf("unexpected maxscale fsGroup, got: %d, want: %d", fsGroup, tt.wantGroup)
			}
		})
	}
}

func TestMaxscalePodBuilderSidecarContainers(t *testing.T) {
	builder := newDefaultTestBuilder(t)

	tests := []struct {
		name           string
		sidecars       []mariadbv1alpha1.Container
		wantContainers []string
	}{
		{
			name:           "no sidecars",
			sidecars:       nil,
			wantContainers: []string{MaxScaleContainerName},
		},
		{
			name: "named and unnamed sidecars",
			sidecars: []mariadbv1alpha1.Container{
				{Name: "query-logs", Image: "busybox:1.37"},
				{Image: "busybox:1.37"},
			},
			wantContainers: []string{MaxScaleContainerName, "query-logs", "sidecar-1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mxs := &mariadbv1alpha1.MaxScale{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-maxscale-sidecars",
				},
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Image: "mariadb/maxscale:23.08.13-2",
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						SidecarContainers: tt.sidecars,
					},
				},
			}
			podTpl, err := builder.maxscalePodTemplate(mxs, nil)
			if err != nil {
				t.Fatalf("unexpected error building MaxScale Pod template: %v", err)
			}
			got := make([]string, len(podTpl.Spec.Containers))
			for i, container := range podTpl.Spec.Containers {
				got[i] = container.Name
			}
			if !reflect.DeepEqual(got, tt.wantContainers) {
				t.Errorf("unexpected container names, got: %v, want: %v", got, tt.wantContainers)
			}
		})
	}
}

func TestMaxscalePodBuilderVolumes(t *testing.T) {
	d, err := discovery.NewFakeDiscovery()
	if err != nil {
		t.Fatalf("unexpected error getting discovery: %v", err)
	}
	builder := newTestBuilder(d)

	defaultVolumes := []string{ConfigVolume, RunVolume, LogVolume, CacheVolume}

	tests := []struct {
		name        string
		volumes     []mariadbv1alpha1.Volume
		wantVolumes []string
	}{
		{
			name:        "no volumes",
			volumes:     nil,
			wantVolumes: defaultVolumes,
		},
		{
			name: "single volume",
			volumes: []mariadbv1alpha1.Volume{
				{
					Name: "maxscale-extra-config",
					VolumeSource: mariadbv1alpha1.VolumeSource{
						ConfigMap: &mariadbv1alpha1.ConfigMapVolumeSource{
							LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
								Name: "maxscale-extra-config",
							},
						},
					},
				},
			},
			wantVolumes: append(slices.Clone(defaultVolumes), "maxscale-extra-config"),
		},
		{
			name: "multiple volumes",
			volumes: []mariadbv1alpha1.Volume{
				{
					Name: "maxscale-extra-config",
					VolumeSource: mariadbv1alpha1.VolumeSource{
						ConfigMap: &mariadbv1alpha1.ConfigMapVolumeSource{
							LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
								Name: "maxscale-extra-config",
							},
						},
					},
				},
				{
					Name: "maxscale-scratch",
					VolumeSource: mariadbv1alpha1.VolumeSource{
						StorageVolumeSource: mariadbv1alpha1.StorageVolumeSource{
							EmptyDir: &mariadbv1alpha1.EmptyDirVolumeSource{},
						},
					},
				},
			},
			wantVolumes: append(slices.Clone(defaultVolumes), "maxscale-extra-config", "maxscale-scratch"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mxs := &mariadbv1alpha1.MaxScale{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-maxscale-builder",
				},
				Spec: mariadbv1alpha1.MaxScaleSpec{
					MaxScalePodTemplate: mariadbv1alpha1.MaxScalePodTemplate{
						Volumes: tt.volumes,
					},
				},
			}

			podTpl, err := builder.maxscalePodTemplate(mxs, nil)
			if err != nil {
				t.Fatalf("unexpected error building MaxScale Pod template: %v", err)
			}

			gotVolumes := make([]string, len(podTpl.Spec.Volumes))
			for i, v := range podTpl.Spec.Volumes {
				gotVolumes[i] = v.Name
			}
			if !reflect.DeepEqual(gotVolumes, tt.wantVolumes) {
				t.Errorf("unexpected volumes, got: %v, want: %v", gotVolumes, tt.wantVolumes)
			}

			// the user defined volumes must keep their source after being converted to the Kubernetes type
			for _, volume := range tt.volumes {
				idx := slices.IndexFunc(podTpl.Spec.Volumes, func(v corev1.Volume) bool {
					return v.Name == volume.Name
				})
				if idx == -1 {
					t.Fatalf("expected volume '%s' to have been added", volume.Name)
				}
				if got, want := podTpl.Spec.Volumes[idx], volume.ToKubernetesType(); !reflect.DeepEqual(got, want) {
					t.Errorf("unexpected volume '%s', got: %v, want: %v", volume.Name, got, want)
				}
			}
		})
	}
}

func TestMariadbPodBuilderStorageEmptyDir(t *testing.T) {
	d, err := discovery.NewFakeDiscovery()
	if err != nil {
		t.Fatalf("unexpected error getting discovery: %v", err)
	}
	builder := newTestBuilder(d)

	tests := []struct {
		name         string
		storage      mariadbv1alpha1.Storage
		wantEmptyDir *corev1.EmptyDirVolumeSource
	}{
		{
			name: "ephemeral disabled",
			storage: mariadbv1alpha1.Storage{
				Size: ptr.To(resource.MustParse("300Mi")),
			},
			wantEmptyDir: nil,
		},
		{
			name: "ephemeral without emptyDir",
			storage: mariadbv1alpha1.Storage{
				Ephemeral: ptr.To(true),
			},
			wantEmptyDir: &corev1.EmptyDirVolumeSource{},
		},
		{
			name: "ephemeral with sizeLimit",
			storage: mariadbv1alpha1.Storage{
				Ephemeral: ptr.To(true),
				EmptyDir: &mariadbv1alpha1.EmptyDirVolumeSource{
					SizeLimit: ptr.To(resource.MustParse("300Mi")),
				},
			},
			wantEmptyDir: &corev1.EmptyDirVolumeSource{
				SizeLimit: ptr.To(resource.MustParse("300Mi")),
			},
		},
		{
			name: "ephemeral with medium and sizeLimit",
			storage: mariadbv1alpha1.Storage{
				Ephemeral: ptr.To(true),
				EmptyDir: &mariadbv1alpha1.EmptyDirVolumeSource{
					Medium:    corev1.StorageMediumMemory,
					SizeLimit: ptr.To(resource.MustParse("300Mi")),
				},
			},
			wantEmptyDir: &corev1.EmptyDirVolumeSource{
				Medium:    corev1.StorageMediumMemory,
				SizeLimit: ptr.To(resource.MustParse("300Mi")),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mariadb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-mariadb-builder",
				},
				Spec: mariadbv1alpha1.MariaDBSpec{
					Storage: tt.storage,
				},
			}

			podTpl, err := builder.mariadbPodTemplate(mariadb)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}

			var gotEmptyDir *corev1.EmptyDirVolumeSource
			for _, v := range podTpl.Spec.Volumes {
				if v.Name == StorageVolume {
					gotEmptyDir = v.EmptyDir
				}
			}
			if diff := cmp.Diff(tt.wantEmptyDir, gotEmptyDir); diff != "" {
				t.Errorf("unexpected storage emptyDir (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMaxscalePodBuilderEmptyDir(t *testing.T) {
	d, err := discovery.NewFakeDiscovery()
	if err != nil {
		t.Fatalf("unexpected error getting discovery: %v", err)
	}
	builder := newTestBuilder(d)

	tests := []struct {
		name         string
		emptyDir     *mariadbv1alpha1.EmptyDirVolumeSource
		wantEmptyDir *corev1.EmptyDirVolumeSource
	}{
		{
			name:         "no emptyDir",
			emptyDir:     nil,
			wantEmptyDir: &corev1.EmptyDirVolumeSource{},
		},
		{
			name: "sizeLimit",
			emptyDir: &mariadbv1alpha1.EmptyDirVolumeSource{
				SizeLimit: ptr.To(resource.MustParse("300Mi")),
			},
			wantEmptyDir: &corev1.EmptyDirVolumeSource{
				SizeLimit: ptr.To(resource.MustParse("300Mi")),
			},
		},
		{
			name: "medium and sizeLimit",
			emptyDir: &mariadbv1alpha1.EmptyDirVolumeSource{
				Medium:    corev1.StorageMediumMemory,
				SizeLimit: ptr.To(resource.MustParse("300Mi")),
			},
			wantEmptyDir: &corev1.EmptyDirVolumeSource{
				Medium:    corev1.StorageMediumMemory,
				SizeLimit: ptr.To(resource.MustParse("300Mi")),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mxs := &mariadbv1alpha1.MaxScale{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-maxscale-builder",
				},
				Spec: mariadbv1alpha1.MaxScaleSpec{
					Config: mariadbv1alpha1.MaxScaleConfig{
						EmptyDir: tt.emptyDir,
					},
				},
			}

			podTpl, err := builder.maxscalePodTemplate(mxs, nil)
			if err != nil {
				t.Fatalf("unexpected error building MaxScale Pod template: %v", err)
			}

			gotEmptyDirs := make(map[string]*corev1.EmptyDirVolumeSource)
			for _, v := range podTpl.Spec.Volumes {
				if v.EmptyDir != nil {
					gotEmptyDirs[v.Name] = v.EmptyDir
				}
			}
			wantEmptyDirs := map[string]*corev1.EmptyDirVolumeSource{
				RunVolume:   tt.wantEmptyDir,
				LogVolume:   tt.wantEmptyDir,
				CacheVolume: tt.wantEmptyDir,
			}
			if diff := cmp.Diff(wantEmptyDirs, gotEmptyDirs); diff != "" {
				t.Errorf("unexpected emptyDir volumes (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMariadbConfigVolume(t *testing.T) {
	mariadb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{
			Name: "test-mariadb-builder",
		},
		Spec: mariadbv1alpha1.MariaDBSpec{
			Storage: mariadbv1alpha1.Storage{
				Size: ptr.To(resource.MustParse("300Mi")),
			},
		},
	}

	volume := mariadbConfigVolume(mariadb)
	if volume.Projected == nil {
		t.Fatal("expected volume to be projected")
	}
	expectedSources := 1
	if len(volume.Projected.Sources) != expectedSources {
		t.Fatalf("expecting to have %d sources, got: %d", expectedSources, len(volume.Projected.Sources))
	}
	expectedKey := "0-default.cnf"
	if volume.Projected.Sources[0].ConfigMap.Items[0].Key != expectedKey {
		t.Fatalf("expecting to have '%s' key, got: '%s'", expectedKey, volume.Projected.Sources[0].ConfigMap.Items[0].Key)
	}

	mariadb.Spec.MyCnfConfigMapKeyRef = &mariadbv1alpha1.ConfigMapKeySelector{
		LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
			Name: "test",
		},
		Key: "my.cnf",
	}

	volume = mariadbConfigVolume(mariadb)
	if volume.Projected == nil {
		t.Fatal("expected volume to be projected")
	}
	expectedSources = 2
	if len(volume.Projected.Sources) != expectedSources {
		t.Fatalf("expecting to have %d sources, got: %d", expectedSources, len(volume.Projected.Sources))
	}
	expectedKey = "0-default.cnf"
	if volume.Projected.Sources[0].ConfigMap.Items[0].Key != expectedKey {
		t.Fatalf("expecting to have '%s' key, got: '%s'", expectedKey, volume.Projected.Sources[0].ConfigMap.Items[0].Key)
	}
	expectedKey = "my.cnf"
	if volume.Projected.Sources[1].ConfigMap.Items[0].Key != expectedKey {
		t.Fatalf("expecting to have '%s' key, got: '%s'", expectedKey, volume.Projected.Sources[0].ConfigMap.Items[0].Key)
	}
}

func TestMariadbTerminationGracePeriodSeconds(t *testing.T) {
	builder := newDefaultTestBuilder(t)
	objMeta := metav1.ObjectMeta{
		Name: "test-mariadb-termination-grace",
	}

	tests := []struct {
		name string
		tgs  *int64
	}{
		{
			name: "unset",
			tgs:  nil,
		},
		{
			name: "set",
			tgs:  ptr.To(int64(5)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mariadb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: objMeta,
				Spec: mariadbv1alpha1.MariaDBSpec{
					MariaDBPodTemplate: mariadbv1alpha1.MariaDBPodTemplate{
						TerminationGracePeriodSeconds: tt.tgs,
					},
					Storage: mariadbv1alpha1.Storage{
						Size: ptr.To(resource.MustParse("300Mi")),
					},
				},
			}

			podTpl, err := builder.mariadbPodTemplate(mariadb)
			if err != nil {
				t.Fatalf("unexpected error building MariaDB Pod template: %v", err)
			}
			if diff := cmp.Diff(podTpl.Spec.TerminationGracePeriodSeconds, tt.tgs); diff != "" {
				t.Errorf("unexpected TerminationGracePeriodSeconds(-want +got):\n%s", diff)
			}
		})
	}
}
