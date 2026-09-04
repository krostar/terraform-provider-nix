//go:build smoke

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	nixcli "github.com/krostar/terraform-provider-nix/internal/nix/cli"
)

// TestSmokeDataSourceSystem exercises the provider end to end against a real nix binary, reusing the
// same testdata config as the acceptance test. It needs a working nix and is gated behind the
// "smoke" build tag. Run with:
//
//	go test -tags smoke ./internal/provider/ -run TestSmoke
func Test_dataSourceSystem_smoke(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories(nixcli.New(nixcli.Config{})),
		Steps: []resource.TestStep{{
			ConfigDirectory: config.StaticDirectory("testdata/data_source_system"),
			Check:           resource.TestCheckResourceAttrSet("data.nix_system.test", "system"),
		}},
	})
}
