package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/krostar/test"
)

func Test_storeTargetFromObject(t *testing.T) {
	ctx := t.Context()

	storeTargetAttrTypes := map[string]attr.Type{
		"url":                 types.StringType,
		"use_legacy_protocol": types.BoolType,
		"user":                types.StringType,
		"hostname":            types.StringType,
		"key_path":            types.StringType,
		"compress":            types.BoolType,
		"max_connections":     types.Int64Type,
		"trusted":             types.BoolType,
		"remote_program":      types.StringType,
	}

	t.Run("null object means the local store", func(t *testing.T) {
		var diags diag.Diagnostics

		got := storeTargetFromObject(ctx, types.ObjectNull(storeTargetAttrTypes), "to_store", &diags)
		test.Assert(t, got == nil, "got %v, want nil", got)
		test.Assert(t, !diags.HasError(), "unexpected diags: %v", diags)
	})

	t.Run("raw url is mapped", func(t *testing.T) {
		obj, d := types.ObjectValueFrom(ctx, storeTargetAttrTypes, storeTargetModel{URL: types.StringValue("file:///cache")})
		test.Require(t, !d.HasError(), d)

		var diags diag.Diagnostics

		got := storeTargetFromObject(ctx, obj, "to_store", &diags)
		test.Require(t, !diags.HasError(), diags)
		test.Require(t, got != nil, "got nil target")
		test.Assert(t, got.URL == "file:///cache", "got %q", got.URL)
	})

	t.Run("ssh fields are mapped", func(t *testing.T) {
		obj, d := types.ObjectValueFrom(ctx, storeTargetAttrTypes, storeTargetModel{
			User:           types.StringValue("alice"),
			Hostname:       types.StringValue("host"),
			MaxConnections: types.Int64Value(4),
			Compress:       types.BoolValue(true),
		})
		test.Require(t, !d.HasError(), d)

		var diags diag.Diagnostics

		got := storeTargetFromObject(ctx, obj, "to_store", &diags)
		test.Require(t, !diags.HasError(), diags)
		test.Require(t, got != nil, "got nil target")
		test.Assert(t, got.User == "alice" && got.Hostname == "host" && got.MaxConnections == 4, "got %+v", got)
		test.Assert(t, got.Compress != nil && *got.Compress, "got compress %v", got.Compress)
	})

	t.Run("neither url nor hostname is an error", func(t *testing.T) {
		obj, d := types.ObjectValueFrom(ctx, storeTargetAttrTypes, storeTargetModel{User: types.StringValue("alice")})
		test.Require(t, !d.HasError(), d)

		var diags diag.Diagnostics

		got := storeTargetFromObject(ctx, obj, "to_store", &diags)
		test.Assert(t, got == nil, "got %v, want nil", got)
		test.Assert(t, diags.HasError(), "expected error diagnostics")
	})
}
