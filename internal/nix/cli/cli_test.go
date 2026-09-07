package cli_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krostar/test"

	"github.com/krostar/terraform-provider-nix/internal/nix"
	nixcli "github.com/krostar/terraform-provider-nix/internal/nix/cli"
)

func Test_Build(t *testing.T) {
	client, err := nixcli.New(nixcli.Config{})
	test.Require(t, err == nil, err)

	helloFlake := nix.InstallableFlakeOutput("nixpkgs#hello")

	resultFlake, err := client.Build(t.Context(), nix.BuildRequest{Installable: helloFlake})
	test.Require(t, err == nil, err)
	test.Assert(t, resultFlake.Derivation != "")
	test.Assert(t, func() bool {
		_, ok := resultFlake.Outputs["out"]
		return ok
	}(), "expected an 'out' output, got %v", resultFlake.Outputs)

	t.Run("dry run", func(t *testing.T) {
		resultDry, err := client.Build(t.Context(), nix.BuildRequest{Installable: helloFlake, DryRun: true})
		test.Require(t, err == nil, err)
		test.Assert(t, resultDry.Derivation == resultFlake.Derivation)
	})

	t.Run("build derivation", func(t *testing.T) {
		resultDeriv, err := client.Build(t.Context(), nix.BuildRequest{Installable: nix.InstallableStorePath(resultFlake.Derivation.String() + "^*")})
		test.Require(t, err == nil, err)
		test.Assert(t, resultDeriv.Outputs["out"] == resultFlake.Outputs["out"], "rebuild output mismatch: %q != %q", resultDeriv.Outputs["out"], resultFlake.Outputs["out"])
	})

	t.Run("invalid installable", func(t *testing.T) {
		_, err = client.Build(t.Context(), nix.BuildRequest{})
		test.Assert(t, err != nil && strings.Contains(err.Error(), "installable must be provided"), err)
	})
}

func Test_VerifyStorePath(t *testing.T) {
	client, err := nixcli.New(nixcli.Config{})
	test.Require(t, err == nil, err)

	t.Run("ok", func(t *testing.T) {
		result, err := client.Build(t.Context(), nix.BuildRequest{Installable: nix.InstallableFlakeOutput("nixpkgs#hello")})
		test.Require(t, err == nil, err)

		valid, err := client.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{Installables: []nix.Installable{nix.InstallableStorePath(result.Outputs["out"].String())}})
		test.Require(t, err == nil, err)
		test.Assert(t, valid, "expected freshly-built path to be valid")

		out := nix.InstallableStorePath(result.Outputs["out"].String())
		bogus := nix.InstallableStorePath("/nix/store/00000000000000000000000000000000-nonexistent-1.0")

		valid, err = client.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{Installables: []nix.Installable{bogus}})
		test.Require(t, err == nil, err)
		test.Assert(t, !valid, "expected bogus path to be invalid")

		valid, err = client.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{Installables: []nix.Installable{out, out}})
		test.Require(t, err == nil, err)
		test.Assert(t, valid, "expected batch of valid paths to be valid")

		valid, err = client.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{Installables: []nix.Installable{out, bogus}})
		test.Require(t, err == nil, err)
		test.Assert(t, !valid, "expected batch with one bogus path to be invalid")
	})

	t.Run("invalid installable", func(t *testing.T) {
		_, err := client.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{})
		test.Assert(t, err != nil && strings.Contains(err.Error(), "at least one installable must be provided"), err)
	})
}

func Test_Evaluate(t *testing.T) {
	client, err := nixcli.New(nixcli.Config{})
	test.Require(t, err == nil, err)

	t.Run("expr", func(t *testing.T) {
		var system string

		err := client.Evaluate(t.Context(), nix.EvaluateRequest{
			Installable: nix.InstallableExpression("builtins.currentSystem"),
			Impure:      true,
			ReadOnly:    true,
		}, &system)
		test.Require(t, err == nil, err)

		test.Assert(t, system != "", "empty system")
	})

	t.Run("applyFunc", func(t *testing.T) {
		var out json.RawMessage

		err := client.Evaluate(t.Context(), nix.EvaluateRequest{
			Installable: nix.InstallableExpression("[1 2 3]"),
			ApplyFunc:   "builtins.head",
		}, &out)
		test.Require(t, err == nil, err)

		test.Assert(t, string(out) == "1", "expected 1, got %s", out)
	})

	t.Run("invalid installable", func(t *testing.T) {
		err := client.Evaluate(t.Context(), nix.EvaluateRequest{}, nil)
		test.Assert(t, err != nil && strings.Contains(err.Error(), "installable must be provided"), err)
	})
}

func Test_Copy(t *testing.T) {
	client, err := nixcli.New(nixcli.Config{})
	test.Require(t, err == nil, err)

	result, err := client.Build(t.Context(), nix.BuildRequest{Installable: nix.InstallableFlakeOutput("nixpkgs#hello")})
	test.Require(t, err == nil, err)

	out := nix.InstallableStorePath(result.Outputs["out"].String())
	store := &nix.StoreTarget{URL: "file://" + filepath.Join(t.TempDir(), "store")}

	valid, err := client.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{Installables: []nix.Installable{out}, Store: store})
	test.Require(t, err == nil, err)
	test.Assert(t, !valid, "expected path absent from fresh file store")

	err = client.Copy(t.Context(), nix.CopyRequest{Installables: []nix.Installable{out}, ToStore: store})
	test.Require(t, err == nil, err)

	valid, err = client.VerifyStorePath(t.Context(), nix.VerifyStorePathRequest{Installables: []nix.Installable{out}, Store: store})
	test.Require(t, err == nil, err)
	test.Assert(t, valid, "expected path present after copy")
}
