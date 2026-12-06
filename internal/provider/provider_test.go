package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/solcreek/terraform-provider-linear/internal/fake"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"linear": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for OpenTofu acceptance tests")
	}
	if os.Getenv("TF_ACC_PROVIDER_HOST") == "" {
		t.Setenv("TF_ACC_PROVIDER_HOST", "registry.opentofu.org")
	}
	if os.Getenv("TF_ACC_PROVIDER_NAMESPACE") == "" {
		t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "solcreek")
	}
}

func startFakeLinear(t *testing.T) (*fake.Server, string) {
	t.Helper()
	testAccPreCheck(t)

	srv := fake.Start()
	t.Cleanup(srv.Close)

	cfg := fmt.Sprintf(`
provider "linear" {
  api_key  = "lin_api_fake_test"
  endpoint = %q
}
`, srv.URL())
	return srv, cfg
}
