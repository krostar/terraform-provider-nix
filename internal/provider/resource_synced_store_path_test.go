package provider

import (
	"errors"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/krostar/terraform-provider-nix/internal/nix/double"
)

func Test_resourceSyncedStorePath(t *testing.T) {
	for name, tt := range map[string]struct {
		stubOptions []double.StubOption
		check       resource.TestCheckFunc
		expectError *regexp.Regexp
	}{
		"copy succeeds when source path is valid": {
			stubOptions: []double.StubOption{double.StubWithVerifyStorePathOutput(true, nil)},
			check: resource.TestCheckResourceAttr(
				"nix_synced_store_path.test", "installable.store_path",
				"/nix/store/00000000000000000000000000000000-hello",
			),
		},
		"missing source path surfaces as error": {
			stubOptions: []double.StubOption{double.StubWithVerifyStorePathOutput(false, nil)},
			expectError: regexp.MustCompile("missing in source store"),
		},
		"copy failure surfaces as error": {
			stubOptions: []double.StubOption{
				double.StubWithVerifyStorePathOutput(true, nil),
				double.StubWithCopyOutput(errors.New("copy boom")),
			},
			expectError: regexp.MustCompile("copy boom"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories(double.NewStub(tt.stubOptions...)),
				Steps: []resource.TestStep{{
					ConfigDirectory: config.StaticDirectory("testdata/resource_synced_store_path"),
					Check:           tt.check,
					ExpectError:     tt.expectError,
				}},
			})
		})
	}
}
