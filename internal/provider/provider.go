// SPDX-License-Identifier: MPL-2.0

// Package provider implements the cubecloud Terraform provider.
package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/PaketMutfak/terraform-provider-cubecloud/internal/client"
)

const (
	// EnvHost and EnvAPIKey are read when the provider block leaves host or api_key unset.
	EnvHost   = "CUBECLOUD_HOST"
	EnvAPIKey = "CUBECLOUD_API_KEY"
)

var _ provider.Provider = &CubeCloudProvider{}

// CubeCloudProvider is the cubecloud provider.
type CubeCloudProvider struct {
	// version is the release version, "dev" for a local build and "test" in tests.
	version string
}

// CubeCloudProviderModel is the provider block.
type CubeCloudProviderModel struct {
	Host   types.String `tfsdk:"host"`
	APIKey types.String `tfsdk:"api_key"`
}

// New returns the provider factory for version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &CubeCloudProvider{version: version}
	}
}

func (p *CubeCloudProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cubecloud"
	resp.Version = p.version
}

func (p *CubeCloudProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Cube Cloud tenant through its Platform API (`/api/v1`).",
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				MarkdownDescription: "Tenant URL, such as `https://example.cubecloud.dev`. Falls back to the `" + EnvHost + "` environment variable.",
				Optional:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "Platform API key. It acts as the user who owns it, so admin-only resources need an Admin's key. Falls back to the `" + EnvAPIKey + "` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *CubeCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data CubeCloudProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Host.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("host"), "Unknown Cube Cloud host",
			"host must be known before apply. Set it to a static value or use the "+EnvHost+" environment variable.")
	}
	if data.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Unknown Cube Cloud API key",
			"api_key must be known before apply. Set it to a static value or use the "+EnvAPIKey+" environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	host, apiKey := resolve(data, os.Getenv)
	if host == "" {
		resp.Diagnostics.AddAttributeError(path.Root("host"), "Missing Cube Cloud host",
			"Set host in the provider block or the "+EnvHost+" environment variable.")
	}
	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Missing Cube Cloud API key",
			"Set api_key in the provider block or the "+EnvAPIKey+" environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	c, err := client.New(host, apiKey, fmt.Sprintf("terraform-provider-cubecloud/%s", p.version))
	if err != nil {
		resp.Diagnostics.AddError("Invalid Cube Cloud configuration", err.Error())
		return
	}
	resp.DataSourceData = c
	resp.ResourceData = c
}

// resolve takes host and api_key from the provider block, or else from the environment.
func resolve(data CubeCloudProviderModel, getenv func(string) string) (host, apiKey string) {
	host = data.Host.ValueString()
	if host == "" {
		host = getenv(EnvHost)
	}
	apiKey = data.APIKey.ValueString()
	if apiKey == "" {
		apiKey = getenv(EnvAPIKey)
	}
	return host, apiKey
}

func (p *CubeCloudProvider) Resources(_ context.Context) []func() resource.Resource {
	return nil
}

func (p *CubeCloudProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
