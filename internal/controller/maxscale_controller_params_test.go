package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	mxsclient "github.com/mariadb-operator/mariadb-operator/v26/pkg/maxscale/client"
)

type fakeMaxScaleGlobals struct {
	mu          sync.Mutex
	parameters  map[string]any
	modifiable  map[string]bool
	patches     []map[string]any
	moduleReads int
}

func (f *fakeMaxScaleGlobals) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/maxscale":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"id": "maxscale", "type": "maxscale", "attributes": map[string]any{"parameters": f.parameters},
		}})
	case r.Method == http.MethodGet && r.URL.Path == "/maxscale/modules/maxscale":
		f.moduleReads++
		var parameters []map[string]any
		for name, modifiable := range f.modifiable {
			parameters = append(parameters, map[string]any{"name": name, "modifiable": modifiable})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
			"id": "maxscale", "type": "module", "attributes": map[string]any{"parameters": parameters},
		}})
	case r.Method == http.MethodPatch && r.URL.Path == "/maxscale":
		body, _ := io.ReadAll(r.Body)
		var object struct {
			Data struct {
				Attributes struct {
					Parameters map[string]any `json:"parameters"`
				} `json:"attributes"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &object); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for name, value := range object.Data.Attributes.Parameters {
			if !f.modifiable[name] {
				http.Error(w, fmt.Sprintf(`{"errors":[{"detail":"%s cannot be modified at runtime"}]}`, name), http.StatusBadRequest)
				return
			}
			f.parameters[name] = value
		}
		f.patches = append(f.patches, object.Data.Attributes.Parameters)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, r.Method+" "+r.URL.Path, http.StatusNotFound)
	}
}

func TestARunningMaxScaleTakesItsConfigParamsWithoutARestart(t *testing.T) {
	fake := &fakeMaxScaleGlobals{
		parameters: map[string]any{
			"max_auth_errors_until_block": 10,
			"admin_host":                  "0.0.0.0",
			"config_sync_cluster":         "mariadbmon-monitor",
		},
		modifiable: map[string]bool{
			"max_auth_errors_until_block": true,
			"admin_host":                  false,
			"config_sync_cluster":         true,
		},
	}
	server := httptest.NewServer(fake)
	defer server.Close()
	client, err := mxsclient.NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	mxs := &mariadbv1alpha1.MaxScale{Spec: mariadbv1alpha1.MaxScaleSpec{Config: mariadbv1alpha1.MaxScaleConfig{
		Params: map[string]string{
			"max_auth_errors_until_block": "0",
			"admin_host":                  "127.0.0.1",
			"config_sync_cluster":         "",
		},
	}}}
	api := newMaxScaleAPI(mxs, client, nil)
	ctx := context.Background()

	if err := api.reconcileRuntimeParameters(ctx); err != nil {
		t.Fatalf("reconcileRuntimeParameters: %v", err)
	}
	if len(fake.patches) != 1 {
		t.Fatalf("patches = %v, want one", fake.patches)
	}
	patch := fake.patches[0]
	if len(patch) != 1 || patch["max_auth_errors_until_block"] != float64(0) {
		t.Errorf("patch = %v, want only max_auth_errors_until_block 0: admin_host takes a restart and config sync is the Sync phase's", patch)
	}
	if fake.parameters["config_sync_cluster"] != "mariadbmon-monitor" {
		t.Errorf("config_sync_cluster = %v, the patch turned config sync off", fake.parameters["config_sync_cluster"])
	}

	reads := fake.moduleReads
	mxs.Spec.Config.Params = map[string]string{"max_auth_errors_until_block": "0"}
	if err := api.reconcileRuntimeParameters(ctx); err != nil {
		t.Fatalf("reconcileRuntimeParameters again: %v", err)
	}
	if len(fake.patches) != 1 || fake.moduleReads != reads {
		t.Errorf("a MaxScale already on the spec got %d patches and %d module reads, want 1 and 0",
			len(fake.patches), fake.moduleReads-reads)
	}
}
