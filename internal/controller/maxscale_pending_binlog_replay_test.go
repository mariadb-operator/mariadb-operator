package controller

import (
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"k8s.io/utils/ptr"
)

func TestDesiredServerMaintenance(t *testing.T) {
	tests := []struct {
		name        string
		maintenance *bool
		pending     bool
		want        bool
	}{
		{name: "unset and replay pending", maintenance: nil, pending: true, want: true},
		{name: "unset and replay done", maintenance: nil, pending: false, want: false},
		{name: "explicit true and replay pending", maintenance: ptr.To(true), pending: true, want: true},
		{name: "explicit true and replay done", maintenance: ptr.To(true), pending: false, want: true},
		{name: "explicit false and replay pending", maintenance: ptr.To(false), pending: true, want: false},
		{name: "explicit false and replay done", maintenance: ptr.To(false), pending: false, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := &mariadbv1alpha1.MaxScaleServer{Maintenance: tt.maintenance}
			if got := desiredServerMaintenance(srv, tt.pending); got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestMaxScaleServerIsMaintenance(t *testing.T) {
	if (&mariadbv1alpha1.MaxScaleServer{}).IsMaintenance() {
		t.Fatal("expected unset maintenance to report false")
	}
	if !(&mariadbv1alpha1.MaxScaleServer{Maintenance: ptr.To(true)}).IsMaintenance() {
		t.Fatal("expected explicit true maintenance to report true")
	}
	if (&mariadbv1alpha1.MaxScaleServer{Maintenance: ptr.To(false)}).IsMaintenance() {
		t.Fatal("expected explicit false maintenance to report false")
	}
}
