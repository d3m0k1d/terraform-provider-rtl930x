package main

import (
	"context"
	"log"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/d3m0k1d/rtl930x",
	})
	if err != nil {
		log.Fatal(err)
	}
}
