package nodebalancer

import (
	"github.com/crossplane/upjet/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("linode_nodebalancer", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "linode"
		r.ShortGroup = "nodebalancer"
		r.UseAsync = true

		// upjet can't convert plugin framework nested attributes; define them explicitly.
		r.TerraformResource.Schema["vpcs"] = &schema.Schema{
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"ipv4_range": {
						Type:     schema.TypeString,
						Optional: true,
						Computed: true,
					},
					"ipv4_range_auto_assign": {
						Type:     schema.TypeBool,
						Optional: true,
					},
					"ipv6_range": {
						Type:     schema.TypeString,
						Optional: true,
						Computed: true,
					},
					"subnet_id": {
						Type:     schema.TypeFloat,
						Required: true,
					},
				},
			},
		}
	})
}
