package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

type (
	dataSourceSystem      struct{ nix nix.Client }
	dataSourceSystemModel struct {
		System types.String `tfsdk:"system"`
	}
)

func newDataSourceSystem() datasource.DataSource { return new(dataSourceSystem) }

func (*dataSourceSystem) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system"
}

func (*dataSourceSystem) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve the current nix system double (e.g. x86_64-linux, aarch64-darwin).",
		Attributes: map[string]schema.Attribute{
			"system": schema.StringAttribute{
				MarkdownDescription: "The nix system double of the host running the provider.",
				Computed:            true,
			},
		},
	}
}

func (d *dataSourceSystem) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	n, ok := req.ProviderData.(nix.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected configure data type", fmt.Sprintf("Expected nix.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}

	d.nix = n
}

func (d *dataSourceSystem) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var system string
	if err := d.nix.Evaluate(ctx, nix.EvaluateRequest{
		Installable: nix.InstallableExpression("builtins.currentSystem"),
		Impure:      true,
		ReadOnly:    true,
	}, &system); err != nil {
		resp.Diagnostics.AddError("Unable to evaluate builtins.currentSystem", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &dataSourceSystemModel{System: types.StringValue(system)})...)
}
