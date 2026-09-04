package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/krostar/test"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

func Test_installableModel_dto(t *testing.T) {
	for name, tt := range map[string]struct {
		model    installableModel
		wantType nix.InstallableType
		wantRaw  string
		wantErr  bool
	}{
		"flake output": {model: installableModel{FlakeOutput: types.StringValue("nixpkgs#hello")}, wantType: nix.InstallableTypeFlakeOutput, wantRaw: "nixpkgs#hello"},
		"file":         {model: installableModel{File: types.StringValue("./default.nix")}, wantType: nix.InstallableTypeFile, wantRaw: "./default.nix"},
		"store path":   {model: installableModel{StorePath: types.StringValue("/nix/store/abc")}, wantType: nix.InstallableTypeStorePath, wantRaw: "/nix/store/abc"},
		"expression":   {model: installableModel{Expression: types.StringValue("1 + 1")}, wantType: nix.InstallableTypeExpression, wantRaw: "1 + 1"},
		"none set":     {model: installableModel{}, wantErr: true},
		"multiple set": {model: installableModel{FlakeOutput: types.StringValue("a"), Expression: types.StringValue("1")}, wantErr: true},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := tt.model.dto()
			if tt.wantErr {
				test.Assert(t, err != nil, "expected an error, got nil")
				return
			}

			test.Require(t, err == nil, err)
			test.Assert(t, got.Type() == tt.wantType, "got type %v, want %v", got.Type(), tt.wantType)
			test.Assert(t, got.String() == tt.wantRaw, "got %q, want %q", got.String(), tt.wantRaw)
		})
	}
}

func Test_storePathInstallables(t *testing.T) {
	got := storePathInstallables(map[string]string{
		"out": "/nix/store/aaa",
		"dev": "/nix/store/bbb",
	})

	test.Require(t, len(got) == 2, "got %d installables, want 2", len(got))

	raws := make(map[string]bool, len(got))
	for _, installable := range got {
		test.Assert(t, installable.Type() == nix.InstallableTypeStorePath, "got type %v, want store-path", installable.Type())
		raws[installable.String()] = true
	}

	test.Assert(t, raws["/nix/store/aaa"] && raws["/nix/store/bbb"], "missing paths, got %v", raws)
}

func Test_installableFromObject(t *testing.T) {
	ctx := t.Context()

	installableAttrTypes := map[string]attr.Type{
		"flake_output": types.StringType,
		"file":         types.StringType,
		"store_path":   types.StringType,
		"expression":   types.StringType,
	}

	obj, d := types.ObjectValueFrom(ctx, installableAttrTypes, installableModel{FlakeOutput: types.StringValue("nixpkgs#hello")})
	test.Require(t, !d.HasError(), d)

	var diags diag.Diagnostics

	got := installableFromObject(ctx, obj, &diags)
	test.Assert(t, !diags.HasError(), "unexpected diags: %v", diags)
	test.Assert(t, got.Type() == nix.InstallableTypeFlakeOutput && got.String() == "nixpkgs#hello", "got %v %q", got.Type(), got.String())

	badObj, d := types.ObjectValueFrom(ctx, installableAttrTypes, installableModel{FlakeOutput: types.StringValue("a"), Expression: types.StringValue("1")})
	test.Require(t, !d.HasError(), d)

	var badDiags diag.Diagnostics

	installableFromObject(ctx, badObj, &badDiags)
	test.Assert(t, badDiags.HasError(), "expected error diagnostics for a multi-field installable")
}
