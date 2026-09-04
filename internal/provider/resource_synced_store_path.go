package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

type (
	resourceSyncedStorePath      struct{ nix nix.Client }
	resourceSyncedStorePathModel struct {
		Installable             types.Object `tfsdk:"installable"`
		FromStore               types.Object `tfsdk:"from_store"`
		ToStore                 types.Object `tfsdk:"to_store"`
		SubstituteOnDestination types.Bool   `tfsdk:"substitute_on_destination"`
		CheckSignatures         types.Bool   `tfsdk:"check_signatures"`
		SSHParameters           types.List   `tfsdk:"ssh_parameters"`
		VerifyDestinationOnRead types.Bool   `tfsdk:"verify_destination_on_read"`
	}
)

func newResourceSyncedStorePath() resource.Resource { return new(resourceSyncedStorePath) }

func (*resourceSyncedStorePath) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_synced_store_path"
}

func (*resourceSyncedStorePath) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Copy a store path closure between two Nix stores.",
		Attributes: map[string]schema.Attribute{
			"installable": schema.SingleNestedAttribute{
				MarkdownDescription: "Nix installable (store path) to synchronize. Exactly one field must be set.",
				Required:            true,
				Attributes:          resourceInstallableAttributes(),
				PlanModifiers:       []planmodifier.Object{objectplanmodifier.RequiresReplace()},
				Validators:          []validator.Object{installableValidator{}},
			},
			"from_store": schema.SingleNestedAttribute{
				MarkdownDescription: "Source Nix store. Omit for the local store.",
				Optional:            true,
				Attributes:          resourceStoreTargetAttributes(),
				PlanModifiers:       []planmodifier.Object{objectplanmodifier.RequiresReplace()},
				Validators:          []validator.Object{storeTargetValidator{}},
			},
			"to_store": schema.SingleNestedAttribute{
				MarkdownDescription: "Destination Nix store. Omit for the local store.",
				Optional:            true,
				Attributes:          resourceStoreTargetAttributes(),
				PlanModifiers:       []planmodifier.Object{objectplanmodifier.RequiresReplace()},
				Validators:          []validator.Object{storeTargetValidator{}},
			},
			"substitute_on_destination": schema.BoolAttribute{
				MarkdownDescription: "Whether to try substitutes on the destination store (only supported by SSH stores).",
				Optional:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"check_signatures": schema.BoolAttribute{
				MarkdownDescription: "Verify that copied paths are signed by trusted keys.",
				Optional:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"ssh_parameters": schema.ListAttribute{
				MarkdownDescription: "Additional SSH options passed through `NIX_SSHOPTS` (e.g. `-o StrictHostKeyChecking=no`).",
				ElementType:         types.StringType,
				Optional:            true,
				PlanModifiers:       []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"verify_destination_on_read": schema.BoolAttribute{
				MarkdownDescription: "When true, every read verifies the closure still exists in the destination store (via `nix path-info`); if it was garbage-collected, the resource is recreated (re-copied) on the next apply. When false (default), reads do nothing and destination drift is not detected.",
				Optional:            true,
			},
		},
	}
}

func (r *resourceSyncedStorePath) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *resourceSyncedStorePath) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resourceSyncedStorePathModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		return
	}

	installable := installableFromObject(ctx, plan.Installable, &resp.Diagnostics)
	fromStore := storeTargetFromObject(ctx, plan.FromStore, "from_store", &resp.Diagnostics)
	toStore := storeTargetFromObject(ctx, plan.ToStore, "to_store", &resp.Diagnostics)

	var sshParameters []string
	resp.Diagnostics.Append(plan.SSHParameters.ElementsAs(ctx, &sshParameters, false)...)

	if resp.Diagnostics.HasError() {
		return
	}

	valid, err := r.nix.VerifyStorePath(ctx, nix.VerifyStorePathRequest{Installables: []nix.Installable{installable}, Store: fromStore, SSHParameters: sshParameters})
	if err != nil {
		resp.Diagnostics.AddError("Unable to verify store path in source store", err.Error())
		return
	}

	if !valid {
		resp.Diagnostics.AddError("Store path missing in source store", fmt.Sprintf("Store path %q does not exist or is invalid in the source store.", installable))
		return
	}

	if err := r.nix.Copy(ctx, nix.CopyRequest{
		Installables:            []nix.Installable{installable},
		FromStore:               fromStore,
		ToStore:                 toStore,
		SubstituteOnDestination: plan.SubstituteOnDestination.ValueBool(),
		CheckSignatures:         plan.CheckSignatures.ValueBool(),
		SSHParameters:           sshParameters,
	}); err != nil {
		resp.Diagnostics.AddError("Unable to copy store path", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resourceSyncedStorePath) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resourceSyncedStorePathModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if !state.VerifyDestinationOnRead.ValueBool() {
		return
	}

	installable := installableFromObject(ctx, state.Installable, &resp.Diagnostics)
	toStore := storeTargetFromObject(ctx, state.ToStore, "to_store", &resp.Diagnostics)

	var sshParameters []string
	resp.Diagnostics.Append(state.SSHParameters.ElementsAs(ctx, &sshParameters, false)...)

	if resp.Diagnostics.HasError() {
		return
	}

	valid, err := r.nix.VerifyStorePath(ctx, nix.VerifyStorePathRequest{
		Installables:  []nix.Installable{installable},
		Store:         toStore,
		SSHParameters: sshParameters,
	})
	if err != nil {
		resp.Diagnostics.AddError("Unable to verify store path in destination store", err.Error())
		return
	}

	if !valid {
		resp.State.RemoveResource(ctx)
	}
}

func (*resourceSyncedStorePath) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan resourceSyncedStorePathModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (*resourceSyncedStorePath) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Delete operation is a no-op for the nix provider.",
		"Nothing is removed from the destination store. Use nix-collect-garbage on the destination if needed.",
	)
}
