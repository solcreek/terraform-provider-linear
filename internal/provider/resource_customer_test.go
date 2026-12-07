package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCustomerStatusAndTierResources_FullLifecycle(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
resource "linear_customer_status" "active" {
  name         = "Active"
  display_name = "Active"
  color        = "#5E6AD2"
  description  = "Paying active customers"
  position     = 0
}

resource "linear_customer_tier" "plus" {
  name         = "Teachify Plus"
  display_name = "Teachify Plus"
  color        = "#8A8F98"
  description  = "Enterprise tier"
  position     = 2965.74
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_customer_status.active", "name", "Active"),
					resource.TestCheckResourceAttr("linear_customer_status.active", "color", "#5E6AD2"),
					resource.TestCheckResourceAttr("linear_customer_tier.plus", "name", "Teachify Plus"),
					resource.TestCheckResourceAttr("linear_customer_tier.plus", "position", "2965.74"),
				),
			},
			{
				Config: provCfg + `
resource "linear_customer_status" "active" {
  name         = "Active"
  display_name = "Active Account"
  color        = "#0f783c"
  description  = "Updated customer status"
  position     = 1.5
}

resource "linear_customer_tier" "plus" {
  name         = "Teachify Plus"
  display_name = "Teachify Plus VIP"
  color        = "#5E6AD2"
  description  = "Updated tier"
  position     = 2965.74
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_customer_status.active", "display_name", "Active Account"),
					resource.TestCheckResourceAttr("linear_customer_status.active", "position", "1.5"),
					resource.TestCheckResourceAttr("linear_customer_tier.plus", "display_name", "Teachify Plus VIP"),
				),
			},
			{
				ResourceName:      "linear_customer_status.active",
				ImportState:       true,
				ImportStateId:     "Active",
				ImportStateVerify: true,
			},
			{
				ResourceName:      "linear_customer_tier.plus",
				ImportState:       true,
				ImportStateId:     "Teachify Plus",
				ImportStateVerify: true,
			},
		},
	})
}
