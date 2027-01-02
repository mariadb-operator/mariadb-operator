package service

import (
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestServiceReconcilerUpdatesSpec(t *testing.T) {
	clientIPConfig := &corev1.SessionAffinityConfig{
		ClientIP: &corev1.ClientIPConfig{
			TimeoutSeconds: ptr.To(int32(10800)),
		},
	}
	tests := []struct {
		name         string
		existingSpec corev1.ServiceSpec
		desiredSpec  corev1.ServiceSpec
		wantSpec     corev1.ServiceSpec
	}{
		{
			name: "Set fields",
			existingSpec: corev1.ServiceSpec{
				Type:                  corev1.ServiceTypeLoadBalancer,
				ExternalTrafficPolicy: corev1.ServiceExternalTrafficPolicyCluster,
				SessionAffinity:       corev1.ServiceAffinityNone,
			},
			desiredSpec: corev1.ServiceSpec{
				Type:                     corev1.ServiceTypeLoadBalancer,
				LoadBalancerIP:           "172.18.0.20",
				LoadBalancerSourceRanges: []string{"10.0.0.0/8"},
				ExternalTrafficPolicy:    corev1.ServiceExternalTrafficPolicyLocal,
				SessionAffinity:          corev1.ServiceAffinityClientIP,
			},
			wantSpec: corev1.ServiceSpec{
				Type:                     corev1.ServiceTypeLoadBalancer,
				LoadBalancerIP:           "172.18.0.20",
				LoadBalancerSourceRanges: []string{"10.0.0.0/8"},
				ExternalTrafficPolicy:    corev1.ServiceExternalTrafficPolicyLocal,
				SessionAffinity:          corev1.ServiceAffinityClientIP,
			},
		},
		{
			name: "Update fields",
			existingSpec: corev1.ServiceSpec{
				Type:                     corev1.ServiceTypeLoadBalancer,
				LoadBalancerIP:           "172.18.0.20",
				LoadBalancerSourceRanges: []string{"10.0.0.0/8", "192.168.0.0/16"},
				ExternalTrafficPolicy:    corev1.ServiceExternalTrafficPolicyLocal,
				SessionAffinity:          corev1.ServiceAffinityClientIP,
				SessionAffinityConfig:    clientIPConfig,
			},
			desiredSpec: corev1.ServiceSpec{
				Type:                     corev1.ServiceTypeLoadBalancer,
				LoadBalancerIP:           "172.18.0.21",
				LoadBalancerSourceRanges: []string{"10.0.0.0/8"},
				ExternalTrafficPolicy:    corev1.ServiceExternalTrafficPolicyCluster,
				SessionAffinity:          corev1.ServiceAffinityClientIP,
			},
			wantSpec: corev1.ServiceSpec{
				Type:                     corev1.ServiceTypeLoadBalancer,
				LoadBalancerIP:           "172.18.0.21",
				LoadBalancerSourceRanges: []string{"10.0.0.0/8"},
				ExternalTrafficPolicy:    corev1.ServiceExternalTrafficPolicyCluster,
				SessionAffinity:          corev1.ServiceAffinityClientIP,
				SessionAffinityConfig:    clientIPConfig,
			},
		},
		{
			name: "Remove fields",
			existingSpec: corev1.ServiceSpec{
				Type:                     corev1.ServiceTypeLoadBalancer,
				LoadBalancerIP:           "172.18.0.20",
				LoadBalancerSourceRanges: []string{"10.0.0.0/8"},
				ExternalTrafficPolicy:    corev1.ServiceExternalTrafficPolicyLocal,
				SessionAffinity:          corev1.ServiceAffinityClientIP,
				SessionAffinityConfig:    clientIPConfig,
			},
			desiredSpec: corev1.ServiceSpec{
				Type: corev1.ServiceTypeLoadBalancer,
			},
			wantSpec: corev1.ServiceSpec{
				Type:           corev1.ServiceTypeLoadBalancer,
				LoadBalancerIP: "172.18.0.20",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			objMeta := metav1.ObjectMeta{
				Name:      "mariadb",
				Namespace: "default",
			}
			existingSvc := &corev1.Service{ObjectMeta: objMeta, Spec: tt.existingSpec}
			desiredSvc := &corev1.Service{ObjectMeta: objMeta, Spec: tt.desiredSpec}
			fakeClient := fake.NewClientBuilder().WithObjects(existingSvc).Build()

			if err := NewServiceReconciler(fakeClient).Reconcile(t.Context(), desiredSvc); err != nil {
				t.Fatalf("unexpected error reconciling Service: %v", err)
			}

			var svc corev1.Service
			if err := fakeClient.Get(t.Context(), client.ObjectKeyFromObject(desiredSvc), &svc); err != nil {
				t.Fatalf("unexpected error getting Service: %v", err)
			}
			if !reflect.DeepEqual(svc.Spec, tt.wantSpec) {
				t.Errorf("unexpected Service spec: got %v, want %v", svc.Spec, tt.wantSpec)
			}
		})
	}
}

func Test_updateServicePorts(t *testing.T) {
	t.Run("Nil services", func(t *testing.T) {
		updateServicePorts(nil, nil)
	})

	t.Run("Existing service has no ports", func(t *testing.T) {
		existingSvc := &corev1.Service{}
		desiredSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		expectedSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		updateServicePorts(existingSvc, desiredSvc)

		if !reflect.DeepEqual(existingSvc, expectedSvc) {
			t.Errorf("updateServicePorts() = %v, want %v", existingSvc, expectedSvc)
		}
	})

	t.Run("Existing service has ports with overlapping ports", func(t *testing.T) {
		existingSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     80,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		desiredSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     80,
						Protocol: corev1.ProtocolTCP,
					},
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		expectedSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     80,
						Protocol: corev1.ProtocolTCP,
					},
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		updateServicePorts(existingSvc, desiredSvc)

		if !reflect.DeepEqual(existingSvc, expectedSvc) {
			t.Errorf("updateServicePorts() = %v, want %v", existingSvc, expectedSvc)
		}
	})

	t.Run("Desired service has NodePort type and existing port has non-zero NodePort", func(t *testing.T) {
		existingSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30000,
					},
				},
			},
		}

		desiredSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Type: corev1.ServiceTypeNodePort,
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		expectedSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30000,
					},
				},
			},
		}

		updateServicePorts(existingSvc, desiredSvc)

		if !reflect.DeepEqual(existingSvc, expectedSvc) {
			t.Errorf("updateServicePorts() = %v, want %v", existingSvc, expectedSvc)
		}
	})

	t.Run("Desired service has ClusterIP type and existing port has non-zero NodePort", func(t *testing.T) {
		existingSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30000,
					},
					{
						Port:     80,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30001,
					},
				},
			},
		}

		desiredSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Type: corev1.ServiceTypeClusterIP,
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		expectedSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
					{
						Port:     80,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		updateServicePorts(existingSvc, desiredSvc)

		if !reflect.DeepEqual(existingSvc, expectedSvc) {
			t.Errorf("updateServicePorts() = %v, want %v", existingSvc, expectedSvc)
		}
	})

	t.Run("Desired service has LoadBalancer type and existing port has non-zero NodePort", func(t *testing.T) {
		existingSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30000,
					},
					{
						Port:     80,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30001,
					},
				},
			},
		}

		desiredSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Type: corev1.ServiceTypeLoadBalancer,
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
					},
				},
			},
		}

		expectedSvc := &corev1.Service{
			Spec: corev1.ServiceSpec{
				Ports: []corev1.ServicePort{
					{
						Port:     3306,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30000,
					},
					{
						Port:     80,
						Protocol: corev1.ProtocolTCP,
						NodePort: 30001,
					},
				},
			},
		}

		updateServicePorts(existingSvc, desiredSvc)

		if !reflect.DeepEqual(existingSvc, expectedSvc) {
			t.Errorf("updateServicePorts() = %v, want %v", existingSvc, expectedSvc)
		}
	})
}
