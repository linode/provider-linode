package image

import (
	"github.com/crossplane/upjet/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("linode_image", func(r *config.Resource) {
		// We need to override the default group that upjet generated for
		// this resource, which would be "linode"
		r.ShortGroup = "image"
		r.References["linode_id"] = config.Reference{
			Type: "github.com/linode/provider-linode/apis/instance/v1alpha1.Instance",
		}

		r.References["disk_id"] = config.Reference{
			Type: "github.com/linode/provider-linode/apis/instance/v1alpha1.Disk",
		}

		// upjet can't convert plugin framework nested attributes; define them explicitly.
		r.TerraformResource.Schema["image_sharing"] = &schema.Schema{
			Type:     schema.TypeList,
			MaxItems: 1,
			Computed: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"shared_by": {
						Type:     schema.TypeList,
						MaxItems: 1,
						Computed: true,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"sharegroup_id": {
									Type:     schema.TypeFloat,
									Computed: true,
								},
								"sharegroup_label": {
									Type:     schema.TypeString,
									Computed: true,
								},
								"sharegroup_uuid": {
									Type:     schema.TypeString,
									Computed: true,
								},
								"source_image_id": {
									Type:     schema.TypeString,
									Computed: true,
								},
							},
						},
					},
					"shared_with": {
						Type:     schema.TypeList,
						MaxItems: 1,
						Computed: true,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"sharegroup_count": {
									Type:     schema.TypeFloat,
									Computed: true,
								},
								"sharegroup_list_url": {
									Type:     schema.TypeString,
									Computed: true,
								},
							},
						},
					},
				},
			},
		}
	})
}
