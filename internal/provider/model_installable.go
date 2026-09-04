package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

// installableModel is a one-of union describing a nix installable. Exactly one field must be set.
type installableModel struct {
	FlakeOutput types.String `tfsdk:"flake_output"`
	File        types.String `tfsdk:"file"`
	StorePath   types.String `tfsdk:"store_path"`
	Expression  types.String `tfsdk:"expression"`
}

func (m installableModel) dto() (nix.Installable, error) {
	set := 0

	var result nix.Installable

	if v := m.FlakeOutput.ValueString(); v != "" {
		set++
		result = nix.InstallableFlakeOutput(v)
	}

	if v := m.File.ValueString(); v != "" {
		set++
		result = nix.InstallableFile(v)
	}

	if v := m.StorePath.ValueString(); v != "" {
		set++
		result = nix.InstallableStorePath(v)
	}

	if v := m.Expression.ValueString(); v != "" {
		set++
		result = nix.InstallableExpression(v)
	}

	if set != 1 {
		return nix.Installable{}, errors.New("installable requires exactly one of flake_output, file, store_path or expression to be set")
	}

	return result, nil
}

// installableFromObject decodes a nix installable from an object attribute value.
func installableFromObject(ctx context.Context, obj types.Object, diags *diag.Diagnostics) nix.Installable {
	var model installableModel
	if diags.Append(obj.As(ctx, &model, basetypes.ObjectAsOptions{})...); diags.HasError() {
		return nix.Installable{}
	}

	installable, err := model.dto()
	if err != nil {
		diags.AddError("Invalid installable", err.Error())
	}

	return installable
}

// storePathInstallables maps a set of store paths (output name -> path) to store-path installables.
func storePathInstallables(paths map[string]string) []nix.Installable {
	installables := make([]nix.Installable, 0, len(paths))
	for _, path := range paths {
		installables = append(installables, nix.InstallableStorePath(path))
	}
	return installables
}

// installableValidator checks, at plan time, that an installable object sets exactly one of its
// fields. It mirrors the runtime check in installableModel.dto() so misconfigurations surface
// during `terraform validate`/`plan` rather than at apply.
type installableValidator struct{}

func (installableValidator) Description(context.Context) string {
	return "the installable references a single nix installable"
}

func (v installableValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (installableValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	var model installableModel
	if resp.Diagnostics.Append(req.ConfigValue.As(ctx, &model, basetypes.ObjectAsOptions{})...); resp.Diagnostics.HasError() {
		return
	}

	if model.FlakeOutput.IsUnknown() || model.File.IsUnknown() || model.StorePath.IsUnknown() || model.Expression.IsUnknown() {
		return
	}

	if _, err := model.dto(); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid installable", err.Error())
	}
}

func resourceInstallableAttributes() map[string]rschema.Attribute {
	return map[string]rschema.Attribute{
		"flake_output": rschema.StringAttribute{MarkdownDescription: "Flake output reference (e.g. `nixpkgs#hello`).", Optional: true},
		"file":         rschema.StringAttribute{MarkdownDescription: "Path to a nix file (passed via `--file`).", Optional: true},
		"store_path":   rschema.StringAttribute{MarkdownDescription: "Direct store path reference.", Optional: true},
		"expression":   rschema.StringAttribute{MarkdownDescription: "Nix expression to evaluate (passed via `--expr`).", Optional: true},
	}
}
