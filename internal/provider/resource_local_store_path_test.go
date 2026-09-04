package provider

import (
	"errors"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/krostar/terraform-provider-nix/internal/nix"
	"github.com/krostar/terraform-provider-nix/internal/nix/double"
)

func Test_resourceLocalStorePath(t *testing.T) {
	helloBuild := &nix.BuildResult{
		Derivation: "/nix/store/00000000000000000000000000000000-hello.drv",
		Outputs:    map[string]nix.StorePath{"out": "/nix/store/11111111111111111111111111111111-hello"},
	}

	// error and validation scenarios (single step).
	for name, tt := range map[string]struct {
		configDir   string
		stubOptions []double.StubOption
		expectError *regexp.Regexp
	}{
		"build failure surfaces as error": {
			configDir:   "testdata/resource_local_store_path",
			stubOptions: []double.StubOption{double.StubWithBuildOutput(nil, errors.New("build boom"))},
			expectError: regexp.MustCompile("build boom"),
		},
		"invalid installable rejected at plan": {
			configDir:   "testdata/resource_local_store_path_invalid",
			expectError: regexp.MustCompile("exactly one"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories(double.NewStub(tt.stubOptions...)),
				Steps: []resource.TestStep{{
					ConfigDirectory: config.StaticDirectory(tt.configDir),
					ExpectError:     tt.expectError,
				}},
			})
		})
	}

	t.Run("build exposes derivation and outputs then plans stable", func(t *testing.T) {
		stub := double.NewStub(
			double.StubWithBuildOutput(helloBuild, nil),
			double.StubWithVerifyStorePathOutput(true, nil),
			double.StubWithVerifyStorePathOutput(true, nil),
			double.StubWithVerifyStorePathOutput(true, nil),
			double.StubWithVerifyStorePathOutput(true, nil),
		)

		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testProviderFactories(stub),
			Steps: []resource.TestStep{
				{
					ConfigDirectory: config.StaticDirectory("testdata/resource_local_store_path"),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("nix_local_store_path.test", "derivation", "/nix/store/00000000000000000000000000000000-hello.drv"),
						resource.TestCheckResourceAttr("nix_local_store_path.test", "store_paths.out", "/nix/store/11111111111111111111111111111111-hello"),
						resource.TestCheckResourceAttr("nix_local_store_path.test", "derivation_is_valid", "true"),
						resource.TestCheckResourceAttr("nix_local_store_path.test", "store_paths_are_valid", "true"),
					),
				},
				{ // re-apply the same config: nothing was garbage-collected, so the plan is empty.
					ConfigDirectory: config.StaticDirectory("testdata/resource_local_store_path"),
					ConfigPlanChecks: resource.ConfigPlanChecks{
						PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
					},
				},
			},
		})
	})

	t.Run("garbage-collected outputs are reported by read", func(t *testing.T) {
		stub := double.NewStub(
			double.StubWithBuildOutput(helloBuild, nil),
			double.StubWithVerifyStorePathOutput(false, nil),
			double.StubWithVerifyStorePathOutput(false, nil),
			double.StubWithVerifyStorePathOutput(false, nil),
			double.StubWithVerifyStorePathOutput(false, nil),
		)

		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: testProviderFactories(stub),
			Steps: []resource.TestStep{
				{
					ConfigDirectory: config.StaticDirectory("testdata/resource_local_store_path"),
					Check:           resource.TestCheckResourceAttr("nix_local_store_path.test", "store_paths_are_valid", "true"),
				},
				{
					ConfigDirectory: config.StaticDirectory("testdata/resource_local_store_path"),
					Check:           resource.TestCheckResourceAttr("nix_local_store_path.test", "store_paths_are_valid", "false"),
				},
			},
		})
	})
}
