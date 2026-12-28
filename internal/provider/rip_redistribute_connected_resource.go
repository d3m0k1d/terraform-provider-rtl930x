package provider

import "github.com/hashicorp/terraform-plugin-framework/resource"

func NewRIPRedistributeConnectedResource() resource.Resource {
	return newRIPRedistributeSourceResource("connected")
}
