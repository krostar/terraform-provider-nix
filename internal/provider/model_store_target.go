package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

// storeTargetModel describes a nix store: either a raw URL or structured SSH connection fields.
type storeTargetModel struct {
	URL               types.String `tfsdk:"url"`
	UseLegacyProtocol types.Bool   `tfsdk:"use_legacy_protocol"`
	User              types.String `tfsdk:"user"`
	Hostname          types.String `tfsdk:"hostname"`
	KeyPath           types.String `tfsdk:"key_path"`
	Compress          types.Bool   `tfsdk:"compress"`
	MaxConnections    types.Int64  `tfsdk:"max_connections"`
	Trusted           types.Bool   `tfsdk:"trusted"`
	RemoteProgram     types.String `tfsdk:"remote_program"`
}

// storeTargetFromObject decodes a nix store target from an object attribute value.
// It returns nil for a null/unknown object (meaning the local store).
func storeTargetFromObject(ctx context.Context, obj types.Object, name string, diags *diag.Diagnostics) *nix.StoreTarget {
	if obj.IsNull() || obj.IsUnknown() {
		return nil
	}

	var model storeTargetModel
	if diags.Append(obj.As(ctx, &model, basetypes.ObjectAsOptions{})...); diags.HasError() {
		return nil
	}

	target := &nix.StoreTarget{
		URL:               model.URL.ValueString(),
		UseLegacyProtocol: model.UseLegacyProtocol.ValueBool(),
		User:              model.User.ValueString(),
		Hostname:          model.Hostname.ValueString(),
		KeyPath:           model.KeyPath.ValueString(),
		Compress:          model.Compress.ValueBoolPointer(),
		MaxConnections:    model.MaxConnections.ValueInt64(),
		Trusted:           model.Trusted.ValueBoolPointer(),
		RemoteProgram:     model.RemoteProgram.ValueString(),
	}

	if target.URL == "" && target.Hostname == "" {
		diags.AddError("Invalid "+name, name+" requires either `url` or `hostname` to be set.")
		return nil
	}

	return target
}

// storeTargetValidator checks, at plan time, that a provided store target identifies a store via
// either a raw url or a structured SSH connection (hostname). A null object means the local store
// and is always valid. It mirrors validateStoreTarget so misconfigurations surface early.
type storeTargetValidator struct{}

func (storeTargetValidator) Description(context.Context) string {
	return "the store target identifies which nix store to use"
}

func (v storeTargetValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

// ValidateObject reports an error when a provided store target sets neither url nor hostname. Null
// and unknown values are skipped so the check runs at plan time without false positives.
func (storeTargetValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	var model storeTargetModel
	if resp.Diagnostics.Append(req.ConfigValue.As(ctx, &model, basetypes.ObjectAsOptions{})...); resp.Diagnostics.HasError() {
		return
	}

	if model.URL.IsUnknown() || model.Hostname.IsUnknown() {
		return
	}

	if model.URL.ValueString() == "" && model.Hostname.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid store target",
			"a store target requires either `url` or `hostname` to be set.",
		)
	}
}

func resourceStoreTargetAttributes() map[string]rschema.Attribute {
	return map[string]rschema.Attribute{
		"url":                 rschema.StringAttribute{MarkdownDescription: "Raw store URL, used verbatim (e.g. `file:///var/cache`, `s3://bucket`, `ssh://host`). When set, the SSH fields below are ignored.", Optional: true},
		"use_legacy_protocol": rschema.BoolAttribute{MarkdownDescription: "Use the legacy `ssh://` protocol instead of `ssh-ng://`.", Optional: true},
		"user":                rschema.StringAttribute{MarkdownDescription: "SSH username.", Optional: true},
		"hostname":            rschema.StringAttribute{MarkdownDescription: "Remote hostname or IP address.", Optional: true},
		"key_path":            rschema.StringAttribute{MarkdownDescription: "Path to the SSH private key.", Optional: true},
		"compress":            rschema.BoolAttribute{MarkdownDescription: "Enable SSH compression.", Optional: true},
		"max_connections":     rschema.Int64Attribute{MarkdownDescription: "Maximum number of concurrent SSH connections.", Optional: true},
		"trusted":             rschema.BoolAttribute{MarkdownDescription: "Whether the remote store is trusted.", Optional: true},
		"remote_program":      rschema.StringAttribute{MarkdownDescription: "Path to the `nix-daemon`/`nix-store` program on the remote host.", Optional: true},
	}
}
