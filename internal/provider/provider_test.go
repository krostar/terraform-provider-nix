package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/krostar/terraform-provider-nix/internal/nix"
)

func testProviderFactories(client nix.Client) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"nix": providerserver.NewProtocol6WithError(&nixProvider{version: "test", client: client}),
	}
}
