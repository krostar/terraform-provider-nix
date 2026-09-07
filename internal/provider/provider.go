// Package provider implements the terraform-plugin-framework provider for nix.
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/krostar/terraform-provider-nix/internal/nix"
	nixcli "github.com/krostar/terraform-provider-nix/internal/nix/cli"
)

// New creates a new provider.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &nixProvider{version: version} }
}

type (
	nixProvider struct {
		version string
		// client, when non-nil, is used instead of building a nix CLI client.
		// It only use so tests can drive the full terraform lifecycle against a fake nix backend.
		client nix.Client
	}
	nixProviderModel struct {
		NixBinPath                types.String `tfsdk:"nix_bin_path"`
		ExtraExperimentalFeatures types.List   `tfsdk:"extra_experimental_features"`
	}
)

func (p *nixProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "nix"
	resp.Version = p.version
}

func (*nixProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with nix.",
		Attributes: map[string]schema.Attribute{
			"nix_bin_path": schema.StringAttribute{
				MarkdownDescription: "Path to the `nix` binary. Defaults to `nix` (looked up on `PATH`).",
				Optional:            true,
			},
			"extra_experimental_features": schema.ListAttribute{
				MarkdownDescription: "Experimental features to enable in addition to the always-required `nix-command` and `flakes` (passed via `--extra-experimental-features`).",
				ElementType:         types.StringType,
				Optional:            true,
			},
		},
	}
}

func (p *nixProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config nixProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	var extraExperimentalFeatures []string
	resp.Diagnostics.Append(config.ExtraExperimentalFeatures.ElementsAs(ctx, &extraExperimentalFeatures, false)...)

	if resp.Diagnostics.HasError() {
		return
	}

	nixClient := p.client
	if nixClient == nil {
		client, err := nixcli.New(nixcli.Config{
			BinPath:                   config.NixBinPath.ValueString(),
			ExtraExperimentalFeatures: extraExperimentalFeatures,
		})
		if err != nil {
			resp.Diagnostics.AddError("unable to initialize nix client", err.Error())
			return
		}

		nixClient = client
	}

	resp.DataSourceData = nixClient
	resp.ResourceData = nixClient
}

func (*nixProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newResourceLocalStorePath,
		newResourceSyncedStorePath,
	}
}

func (*nixProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newDataSourceEval,
		newDataSourceSystem,
	}
}
