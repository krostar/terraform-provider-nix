package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/krostar/terraform-provider-nix/internal/provider"
)

// set by the goreleaser configuration
var version = "dev"

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	if err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/krostar/nix",
		Debug:   debug,
	}); err != nil {
		log.Fatal(err.Error())
	}
}
