package resources_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccDNSSECKeyFlagUpdates(t *testing.T) {
	testAccPreCheck(t)
	const address = "dnscale_dnssec_key.test"
	name := "tf-key-" + acctest.RandStringFromCharSet(8, acctest.CharSetAlphaNum) + ".example"
	config := func(algorithm string, active, published bool) string {
		return testAccZoneResourceConfig(name, "EU") + fmt.Sprintf(`
resource "dnscale_dnssec_key" "test" {
  zone_id   = dnscale_zone.test.id
  key_type  = "csk"
  active    = %t
  published = %t
  %s
}
`, active, published, algorithm)
	}
	var identity string
	checkIdentity := func(s *terraform.State) error {
		attrs := s.RootModule().Resources[address].Primary.Attributes
		if attrs["dnskey"] == "" || attrs["key_type"] != "csk" {
			return fmt.Errorf("unexpected signing key properties")
		}
		if identity != "" && identity != attrs["dnskey"] {
			return fmt.Errorf("flag update replaced the public DNSKEY")
		}
		identity = attrs["dnskey"]
		return nil
	}
	inPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
	}}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("", true, true), Check: checkIdentity},
			{Config: config("", false, true), ConfigPlanChecks: inPlace, Check: checkIdentity},
			{Config: config(`algorithm = "ECDSAP256SHA256"`, true, true), ConfigPlanChecks: inPlace, Check: checkIdentity},
			{Config: config("", false, false), ConfigPlanChecks: inPlace, Check: checkIdentity},
			{ResourceName: address, ImportState: true, ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"key_type"},
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					attrs := s.RootModule().Resources[address].Primary.Attributes
					return attrs["zone_id"] + "/" + attrs["id"], nil
				}},
			{Config: config(`algorithm = "RSASHA256"
  bits = 1024`, false, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionReplace),
				}}},
			{Config: config(`algorithm = "RSASHA256"
  bits = 2048`, false, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionReplace),
				}}},
		},
	})
}
