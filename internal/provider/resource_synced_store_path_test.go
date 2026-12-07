package provider

import (
	"errors"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/krostar/terraform-provider-nix/internal/nix"
	"github.com/krostar/terraform-provider-nix/internal/nix/double"
)

func Test_resourceSyncedStorePath(t *testing.T) {
	helloBuild := &nix.BuildResult{
		Derivation: "/nix/store/00000000000000000000000000000000-hello.drv",
		Outputs:    map[string]nix.StorePath{"out": "/nix/store/11111111111111111111111111111111-hello"},
	}

	for name, tt := range map[string]struct {
		configDir   string
		stubOptions []double.StubOption
		check       resource.TestCheckFunc
		expectError *regexp.Regexp
	}{
		"copy succeeds when source path is valid": {
			configDir:   "testdata/resource_synced_store_path",
			stubOptions: []double.StubOption{double.StubWithVerifyStorePathOutput(true, nil)},
			check: resource.TestCheckResourceAttr(
				"nix_synced_store_path.test", "installable.store_path",
				"/nix/store/00000000000000000000000000000000-hello",
			),
		},
		"missing source path surfaces as error": {
			configDir:   "testdata/resource_synced_store_path",
			stubOptions: []double.StubOption{double.StubWithVerifyStorePathOutput(false, nil)},
			expectError: regexp.MustCompile("missing in source store"),
		},
		"copy failure surfaces as error": {
			configDir: "testdata/resource_synced_store_path",
			stubOptions: []double.StubOption{
				double.StubWithVerifyStorePathOutput(true, nil),
				double.StubWithCopyOutput(errors.New("copy boom")),
			},
			expectError: regexp.MustCompile("copy boom"),
		},
		"flake output is built locally then copied": {
			configDir:   "testdata/resource_synced_store_path_flake",
			stubOptions: []double.StubOption{double.StubWithBuildOutput(helloBuild, nil)},
			check: resource.TestCheckResourceAttr(
				"nix_synced_store_path.test", "installable.flake_output",
				"nixpkgs#hello",
			),
		},
		"flake output build failure surfaces as error": {
			configDir:   "testdata/resource_synced_store_path_flake",
			stubOptions: []double.StubOption{double.StubWithBuildOutput(nil, errors.New("build boom"))},
			expectError: regexp.MustCompile("build boom"),
		},
		"flake output with a remote source store is rejected": {
			configDir:   "testdata/resource_synced_store_path_flake_remote_source",
			expectError: regexp.MustCompile("cannot be realized in a remote source store"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories(double.NewStub(tt.stubOptions...)),
				Steps: []resource.TestStep{{
					ConfigDirectory: config.StaticDirectory(tt.configDir),
					Check:           tt.check,
					ExpectError:     tt.expectError,
				}},
			})
		})
	}
}
