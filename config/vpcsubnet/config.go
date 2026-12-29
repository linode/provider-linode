package vpcsubnet

import (
	"github.com/crossplane/upjet/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("linode_vpc_subnet", func(r *config.Resource) {
		r.References["vpc_id"] = config.Reference{
			Type: "github.com/linode/provider-linode/apis/vpc/v1alpha1.VPC",
		}

		// upjet can't convert plugin framework nested attributes; define them explicitly.
		r.TerraformResource.Schema["ipv6"] = &schema.Schema{
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"allocated_range": {
						Type:     schema.TypeString,
						Computed: true,
					},
					"range": {
						Type:     schema.TypeString,
						Optional: true,
						Computed: true,
					},
				},
			},
		}
	})
}
