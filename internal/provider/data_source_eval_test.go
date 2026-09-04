package provider

import (
	"encoding/json"
	"errors"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/krostar/terraform-provider-nix/internal/nix"
	"github.com/krostar/terraform-provider-nix/internal/nix/double"
)

func Test_dataSourceEval(t *testing.T) {
	for name, tt := range map[string]struct {
		stubOptions []double.StubOption
		check       resource.TestCheckFunc
		expectError *regexp.Regexp
	}{
		"read exposes evaluation json": {
			stubOptions: []double.StubOption{
				double.StubWithEvaluateOutput(func(_ nix.EvaluateRequest, dest any) error {
					return json.Unmarshal([]byte(`2`), dest)
				}),
			},
			check: resource.TestCheckResourceAttr("data.nix_eval.test", "json", "2"),
		},
		"evaluate failure surfaces as error": {
			stubOptions: []double.StubOption{
				double.StubWithEvaluateOutput(func(nix.EvaluateRequest, any) error {
					return errors.New("eval boom")
				}),
			},
			expectError: regexp.MustCompile("eval boom"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories(double.NewStub(tt.stubOptions...)),
				Steps: []resource.TestStep{{
					ConfigDirectory: config.StaticDirectory("testdata/data_source_eval"),
					Check:           tt.check,
					ExpectError:     tt.expectError,
				}},
			})
		})
	}
}
