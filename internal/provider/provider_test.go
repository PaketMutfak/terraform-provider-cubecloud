// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"testing"

	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestProviderSchemaIsValid(t *testing.T) {
	resp := &fwprovider.SchemaResponse{}
	New("test")().Schema(context.Background(), fwprovider.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
	}
	if diags := resp.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatalf("schema is invalid: %v", diags)
	}
	if !resp.Schema.Attributes["api_key"].IsSensitive() {
		t.Error("api_key must be sensitive")
	}
}

func TestResolvePrefersConfigOverEnvironment(t *testing.T) {
	env := map[string]string{EnvHost: "https://env.cubecloud.dev", EnvAPIKey: "env-key"}
	getenv := func(k string) string { return env[k] }

	host, key := resolve(CubeCloudProviderModel{Host: types.StringNull(), APIKey: types.StringNull()}, getenv)
	if host != "https://env.cubecloud.dev" || key != "env-key" {
		t.Errorf("from env: got %q, %q", host, key)
	}

	host, key = resolve(CubeCloudProviderModel{
		Host:   types.StringValue("https://cfg.cubecloud.dev"),
		APIKey: types.StringValue("cfg-key"),
	}, getenv)
	if host != "https://cfg.cubecloud.dev" || key != "cfg-key" {
		t.Errorf("from config: got %q, %q", host, key)
	}
}
