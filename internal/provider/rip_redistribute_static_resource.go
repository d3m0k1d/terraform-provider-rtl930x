package provider

import "github.com/hashicorp/terraform-plugin-framework/resource"

func NewRIPRedistributeStaticResource() resource.Resource {
	return newRIPRedistributeSourceResource("static")
}
