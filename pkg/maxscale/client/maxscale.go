package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	mdbhttp "github.com/mariadb-operator/mariadb-operator/v26/pkg/http"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type MaxScaleParameters struct {
	ConfigSyncCluster  string          `json:"config_sync_cluster"`
	ConfigSyncUser     string          `json:"config_sync_user"`
	ConfigSyncPassword string          `json:"config_sync_password"`
	ConfigSyncDB       string          `json:"config_sync_db"`
	ConfigSyncInterval metav1.Duration `json:"config_sync_interval"`
	ConfigSyncTimeout  metav1.Duration `json:"config_sync_timeout"`
	Params             MapParams       `json:"-"`
}

func (m MaxScaleParameters) MarshalJSON() ([]byte, error) {
	type MaxScaleParametersInternal MaxScaleParameters // prevent recursion
	bytes, err := json.Marshal(MaxScaleParametersInternal(m))
	if err != nil {
		return nil, err
	}

	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(bytes, &rawMap); err != nil {
		return nil, err
	}

	for k, v := range m.Params {
		if _, ok := rawMap[k]; ok { // prevent overriding
			continue
		}
		bytes, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		rawMap[k] = bytes
	}

	return json.Marshal(rawMap)
}

type MaxScaleConfigSync struct {
	Version int `json:"version"`
}

type MaxScaleAttributes struct {
	ConfigSync *MaxScaleConfigSync `json:"config_sync,omitempty"`
	Parameters MaxScaleParameters  `json:"parameters"`
}

type MaxScaleClient struct {
	GenericClient[*MaxScaleAttributes]
	client *mdbhttp.Client
}

func NewMaxScaleClient(client *mdbhttp.Client) *MaxScaleClient {
	return &MaxScaleClient{
		client: client,
	}
}

func (m *MaxScaleClient) Get(ctx context.Context) (*Data[*MaxScaleAttributes], error) {
	res, err := m.client.Get(ctx, "maxscale", nil, nil)
	if err != nil {
		return nil, err
	}
	var object Object[*MaxScaleAttributes]
	if err := handleResponse(res, &object); err != nil {
		return nil, err
	}
	return &object.Data, nil
}

func (m *MaxScaleClient) Patch(ctx context.Context, attributes *MaxScaleAttributes) error {
	object := &Object[*MaxScaleAttributes]{
		Data: Data[*MaxScaleAttributes]{
			Type:       ObjectTypeMaxScale,
			Attributes: attributes,
		},
	}
	res, err := m.client.Patch(ctx, "maxscale", object, nil, nil)
	if err != nil {
		return err
	}
	return handleResponse(res, nil)
}

type maxScaleParametersAttributes struct {
	Parameters MapParams `json:"parameters"`
}

type maxScaleRawParametersAttributes struct {
	Parameters map[string]json.RawMessage `json:"parameters"`
}

type moduleParameter struct {
	Name       string `json:"name"`
	Modifiable bool   `json:"modifiable"`
}

type moduleAttributes struct {
	Parameters []moduleParameter `json:"parameters"`
}

func (m *MaxScaleClient) GetParameters(ctx context.Context) (map[string]json.RawMessage, error) {
	res, err := m.client.Get(ctx, "maxscale", nil, nil)
	if err != nil {
		return nil, err
	}
	var object Object[maxScaleRawParametersAttributes]
	if err := handleResponse(res, &object); err != nil {
		return nil, err
	}
	return object.Data.Attributes.Parameters, nil
}

func (m *MaxScaleClient) RuntimeParameters(ctx context.Context) (map[string]bool, error) {
	res, err := m.client.Get(ctx, "maxscale/modules/maxscale", nil, nil)
	if err != nil {
		return nil, err
	}
	var object Object[moduleAttributes]
	if err := handleResponse(res, &object); err != nil {
		return nil, err
	}
	modifiable := make(map[string]bool, len(object.Data.Attributes.Parameters))
	for _, p := range object.Data.Attributes.Parameters {
		if p.Modifiable {
			modifiable[p.Name] = true
		}
	}
	return modifiable, nil
}

func (m *MaxScaleClient) PatchParameters(ctx context.Context, params map[string]string) error {
	object := &Object[maxScaleParametersAttributes]{
		Data: Data[maxScaleParametersAttributes]{
			Type:       ObjectTypeMaxScale,
			Attributes: maxScaleParametersAttributes{Parameters: NewMapParams(params)},
		},
	}
	res, err := m.client.Patch(ctx, "maxscale", object, nil, nil)
	if err != nil {
		return err
	}
	return handleResponse(res, nil)
}

func ChangedParameters(desired map[string]string, current map[string]json.RawMessage) (map[string]string, error) {
	changed := make(map[string]string)
	for name, value := range desired {
		want, err := json.Marshal(Param(value))
		if err != nil {
			return nil, fmt.Errorf("error marshaling parameter %q: %v", name, err)
		}
		if got, ok := current[name]; ok && bytes.Equal(bytes.TrimSpace(got), want) {
			continue
		}
		changed[name] = value
	}
	return changed, nil
}

func (m *MaxScaleClient) CallModule(ctx context.Context, module, operation string, args ...string) error {
	path := fmt.Sprintf("maxscale/modules/%s/%s", module, operation)
	rawQuery := strings.Join(args, "&")
	res, err := m.client.Post(ctx, path, nil, nil, &rawQuery)
	if err != nil {
		return err
	}
	return handleResponse(res, nil)
}
