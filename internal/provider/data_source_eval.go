package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

type (
	dataSourceEval      struct{ nix nix.Client }
	dataSourceEvalModel struct {
		Installable types.Object `tfsdk:"installable"`
		ApplyFunc   types.String `tfsdk:"apply_func"`
		Impure      types.Bool   `tfsdk:"impure"`
		ReadOnly    types.Bool   `tfsdk:"read_only"`
		JSON        types.String `tfsdk:"json"`
	}
)

func newDataSourceEval() datasource.DataSource { return new(dataSourceEval) }

func (*dataSourceEval) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_eval"
}

func (*dataSourceEval) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Evaluate a nix expression or installable.",
		Attributes: map[string]schema.Attribute{
			"installable": schema.SingleNestedAttribute{
				MarkdownDescription: "Nix installable. Exactly one field must be set.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"flake_output": schema.StringAttribute{MarkdownDescription: "Flake output reference (e.g. `nixpkgs#hello`).", Optional: true},
					"file":         schema.StringAttribute{MarkdownDescription: "Path to a nix file (passed via `--file`).", Optional: true},
					"store_path":   schema.StringAttribute{MarkdownDescription: "Direct store path reference.", Optional: true},
					"expression":   schema.StringAttribute{MarkdownDescription: "Nix expression to evaluate (passed via `--expr`).", Optional: true},
				},
				Validators: []validator.Object{installableValidator{}},
			},
			"apply_func": schema.StringAttribute{
				MarkdownDescription: "Nix function applied to the evaluation result (passed via `--apply`).",
				Optional:            true,
			},
			"impure": schema.BoolAttribute{
				MarkdownDescription: "Allow access to mutable paths and repositories (passes `--impure`).",
				Optional:            true,
			},
			"read_only": schema.BoolAttribute{
				MarkdownDescription: "Do not instantiate each evaluated derivation (passes `--read-only`).",
				Optional:            true,
			},
			"json": schema.StringAttribute{
				MarkdownDescription: "Evaluation result, JSON-encoded.",
				Computed:            true,
			},
		},
	}
}

func (d *dataSourceEval) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *dataSourceEval) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model dataSourceEvalModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)

	installable := installableFromObject(ctx, model.Installable, &resp.Diagnostics)

	if resp.Diagnostics.HasError() {
		return
	}

	var out json.RawMessage
	if err := d.nix.Evaluate(ctx, nix.EvaluateRequest{
		Installable: installable,
		ApplyFunc:   model.ApplyFunc.ValueString(),
		Impure:      model.Impure.ValueBool(),
		ReadOnly:    model.ReadOnly.ValueBool(),
	}, &out); err != nil {
		resp.Diagnostics.AddError("Unable to evaluate expression", err.Error())
		return
	}

	model.JSON = types.StringValue(string(out))
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
