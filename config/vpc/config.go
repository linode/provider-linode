package vpc

import (
	"github.com/crossplane/upjet/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("linode_vpc", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "linode"
		r.ShortGroup = "vpc"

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
					"allocation_class": {
						Type:     schema.TypeString,
						Optional: true,
					},
					"range": {
						Type:     schema.TypeString,
						Optional: true,
					},
				},
			},
		}
	})
}
