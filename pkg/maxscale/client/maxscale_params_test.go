package client

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
)

const globalParametersResponse = `{
    "data": {
        "id": "maxscale",
        "type": "maxscale",
        "attributes": {
            "parameters": {
                "admin_host": "0.0.0.0",
                "config_sync_cluster": "mariadbmon-monitor",
                "log_info": false,
                "max_auth_errors_until_block": 10,
                "threads": 2
            }
        }
    }
}`

const coreModuleResponse = `{
    "data": {
        "id": "maxscale",
        "type": "module",
        "attributes": {
            "parameters": [
                {"name": "admin_host", "modifiable": false, "type": "string"},
                {"name": "config_sync_cluster", "modifiable": true, "type": "string"},
                {"name": "log_info", "modifiable": true, "type": "bool"},
                {"name": "max_auth_errors_until_block", "modifiable": true, "type": "int"},
                {"name": "threads", "modifiable": true, "type": "count"}
            ]
        }
    }
}`

func TestChangedParameters(t *testing.T) {
	var object Object[maxScaleRawParametersAttributes]
	if err := json.Unmarshal([]byte(globalParametersResponse), &object); err != nil {
		t.Fatal(err)
	}
	current := object.Data.Attributes.Parameters

	changed, err := ChangedParameters(map[string]string{
		"max_auth_errors_until_block": "0",
		"threads":                     "2",
		"admin_host":                  "0.0.0.0",
		"log_info":                    "false",
		"query_retries":               "3",
	}, current)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"max_auth_errors_until_block": "0", "query_retries": "3"}
	if !maps.Equal(changed, want) {
		t.Errorf("changed = %v, want %v", changed, want)
	}

	changed, err = ChangedParameters(map[string]string{"max_auth_errors_until_block": "10", "log_info": "off"}, current)
	if err != nil || len(changed) != 0 {
		t.Errorf("changed = %v (err %v), want nothing for values MaxScale already reports", changed, err)
	}
}

func TestMaxScaleParametersAtRuntime(t *testing.T) {
	var patched []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/maxscale":
			_, _ = io.WriteString(w, globalParametersResponse)
		case r.Method == http.MethodGet && r.URL.Path == "/maxscale/modules/maxscale":
			_, _ = io.WriteString(w, coreModuleResponse)
		case r.Method == http.MethodPatch && r.URL.Path == "/maxscale":
			patched, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	current, err := client.MaxScale.GetParameters(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(current["max_auth_errors_until_block"]) != "10" {
		t.Errorf("max_auth_errors_until_block = %s, want 10", current["max_auth_errors_until_block"])
	}

	modifiable, err := client.MaxScale.RuntimeParameters(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !modifiable["max_auth_errors_until_block"] || modifiable["admin_host"] {
		t.Errorf("modifiable = %v, want max_auth_errors_until_block and not admin_host", modifiable)
	}

	if err := client.MaxScale.PatchParameters(ctx, map[string]string{"max_auth_errors_until_block": "0"}); err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(patched, &body); err != nil {
		t.Fatalf("PATCH body %q: %v", patched, err)
	}
	data, _ := body["data"].(map[string]any)
	attributes, _ := data["attributes"].(map[string]any)
	parameters, _ := attributes["parameters"].(map[string]any)
	if data["type"] != "maxscale" || len(parameters) != 1 || parameters["max_auth_errors_until_block"] != float64(0) {
		t.Errorf("PATCH body = %s, want only max_auth_errors_until_block as the number 0 and no config_sync_* parameter", patched)
	}
}
