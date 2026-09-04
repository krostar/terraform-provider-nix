package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

type (
	resourceLocalStorePath      struct{ nix nix.Client }
	resourceLocalStorePathModel struct {
		Installable                       types.Object `tfsdk:"installable"`
		RecomputeInstallableAfterCreation types.Bool   `tfsdk:"recompute_installable_after_creation"`
		Derivation                        types.String `tfsdk:"derivation"`
		StorePaths                        types.Map    `tfsdk:"store_paths"`
		StorePathsAreValid                types.Bool   `tfsdk:"store_paths_are_valid"`
		DerivationIsValid                 types.Bool   `tfsdk:"derivation_is_valid"`
	}
)

func newResourceLocalStorePath() resource.Resource { return new(resourceLocalStorePath) }

func (*resourceLocalStorePath) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_local_store_path"
}

func (*resourceLocalStorePath) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Build any installable locally and expose its store paths.",
		Attributes: map[string]schema.Attribute{
			"installable": schema.SingleNestedAttribute{
				MarkdownDescription: "Nix installable to build. Exactly one field must be set. Changing it replaces the resource.",
				Required:            true,
				Attributes:          resourceInstallableAttributes(),
				PlanModifiers:       []planmodifier.Object{objectplanmodifier.RequiresReplace()},
				Validators:          []validator.Object{installableValidator{}},
			},
			"recompute_installable_after_creation": schema.BoolAttribute{
				MarkdownDescription: "When true, the installable is re-evaluated (via a dry-run build) on refresh; if it now resolves to a different derivation (e.g. an upstream flake input changed), the resource is recreated. When false (default), upstream changes are not tracked; garbage-collected store paths are still reported via `store_paths_are_valid` and `derivation_is_valid`.",
				Optional:            true,
			},
			"derivation": schema.StringAttribute{
				MarkdownDescription: "Store path of the built derivation (`.drv`).",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"store_paths": schema.MapAttribute{
				MarkdownDescription: "Map of output name (e.g. `out`, `dev`) to its store path.",
				ElementType:         types.StringType,
				Computed:            true,
				PlanModifiers:       []planmodifier.Map{mapplanmodifier.UseStateForUnknown()},
			},
			"store_paths_are_valid": schema.BoolAttribute{
				MarkdownDescription: "Whether all output store paths are currently valid in the local store.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"derivation_is_valid": schema.BoolAttribute{
				MarkdownDescription: "Whether the derivation store path is currently valid in the local store.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *resourceLocalStorePath) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	n, ok := req.ProviderData.(nix.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected configure data type", fmt.Sprintf("Expected nix.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}

	r.nix = n
}

func (r *resourceLocalStorePath) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceLocalStorePathModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if r.buildInstallable(ctx, &plan, installableFromObject(ctx, plan.Installable, &resp.Diagnostics), &resp.Diagnostics); resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceLocalStorePath) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceLocalStorePathModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if state.RecomputeInstallableAfterCreation.ValueBool() {
		installable := installableFromObject(ctx, state.Installable, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		result, err := r.nix.Build(ctx, nix.BuildRequest{Installable: installable, DryRun: true})
		if err != nil {
			resp.Diagnostics.AddError("Unable to recompute derivation for drift detection", err.Error())
			return
		}

		if result.Derivation.String() != state.Derivation.ValueString() {
			resp.State.RemoveResource(ctx)
			return
		}
	}

	derivationIsValid, err := r.nix.VerifyStorePath(ctx, nix.VerifyStorePathRequest{Installables: []nix.Installable{nix.InstallableStorePath(state.Derivation.ValueString())}})
	if err != nil {
		resp.Diagnostics.AddError("Unable to verify derivation store path", err.Error())
		return
	}

	state.DerivationIsValid = types.BoolValue(derivationIsValid)

	var outputs map[string]string
	resp.Diagnostics.Append(state.StorePaths.ElementsAs(ctx, &outputs, false)...)

	if resp.Diagnostics.HasError() {
		return
	}

	storePathsAreValid := true
	if len(outputs) > 0 {
		valid, err := r.nix.VerifyStorePath(ctx, nix.VerifyStorePathRequest{Installables: storePathInstallables(outputs)})
		if err != nil {
			resp.Diagnostics.AddError("Unable to verify output store paths", err.Error())
			return
		}

		storePathsAreValid = valid
	}

	state.StorePathsAreValid = types.BoolValue(storePathsAreValid)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *resourceLocalStorePath) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resourceLocalStorePathModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	derivationValid, err := r.nix.VerifyStorePath(ctx, nix.VerifyStorePathRequest{
		Installables: []nix.Installable{
			nix.InstallableStorePath(state.Derivation.ValueString()),
		},
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to verify derivation store path", err.Error())
		return
	}

	installable := nix.InstallableStorePath(state.Derivation.ValueString() + "^*")
	if !derivationValid {
		if !state.RecomputeInstallableAfterCreation.ValueBool() {
			resp.Diagnostics.AddError(
				"Missing derivation and recompute_installable_after_creation is false",
				fmt.Sprintf("The stored derivation %q no longer exists and the installable cannot be resolved, set recompute_installable_after_creation to allow recomputing the installable.", state.Derivation.ValueString()),
			)
			return
		}

		installable = installableFromObject(ctx, plan.Installable, &resp.Diagnostics)
	}

	if r.buildInstallable(ctx, &plan, installable, &resp.Diagnostics); resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (*resourceLocalStorePath) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Delete operation is a no-op for the nix provider.",
		"Nothing is removed from the nix store. Use nix-collect-garbage if needed.",
	)
}

func (r *resourceLocalStorePath) buildInstallable(ctx context.Context, model *resourceLocalStorePathModel, installable nix.Installable, diags *diag.Diagnostics) {
	if diags.HasError() {
		return
	}

	result, err := r.nix.Build(ctx, nix.BuildRequest{Installable: installable})
	if err != nil {
		diags.AddError("Unable to build installable", err.Error())
		return
	}

	outputs := make(map[string]string, len(result.Outputs))
	for name, storePath := range result.Outputs {
		outputs[name] = storePath.String()
	}

	storePaths, d := types.MapValueFrom(ctx, types.StringType, outputs)
	if diags.Append(d...); diags.HasError() {
		return
	}

	model.Derivation = types.StringValue(result.Derivation.String())
	model.StorePaths = storePaths
	model.DerivationIsValid = types.BoolValue(true)
	model.StorePathsAreValid = types.BoolValue(true)
}
