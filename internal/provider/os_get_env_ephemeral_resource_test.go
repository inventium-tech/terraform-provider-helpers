package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestOsGetEnvEphemeralSchemaSensitive(t *testing.T) {
	var resp ephemeral.SchemaResponse
	(&OsGetEnvEphemeralResource{}).Schema(context.Background(), ephemeral.SchemaRequest{}, &resp)
	for _, name := range []string{"fallback", "value"} {
		attr, ok := resp.Schema.Attributes[name].(schema.StringAttribute)
		if !ok || !attr.Sensitive {
			t.Errorf("%s must be a sensitive string attribute", name)
		}
	}
}

type ephemeralPlanCheck struct{}

const syntheticTransientEphemeralValue = "synthetic-transient-value-not-in-plan-or-state"

func (ephemeralPlanCheck) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	plan, err := json.Marshal(req.Plan)
	if err != nil {
		resp.Error = err
		return
	}
	if bytes.Contains(plan, []byte("synthetic-present")) ||
		bytes.Contains(plan, []byte(syntheticTransientEphemeralValue)) ||
		bytes.Contains(plan, []byte(`"address":"ephemeral.helpers_os_get_env`)) {
		resp.Error = fmt.Errorf("ephemeral value or resource address found in saved plan")
	}
}

type ephemeralStateCheck struct{}

func (ephemeralStateCheck) CheckState(_ context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	state, err := json.Marshal(req.State)
	if err != nil {
		resp.Error = err
		return
	}
	if bytes.Contains(state, []byte(syntheticTransientEphemeralValue)) ||
		bytes.Contains(state, []byte(`"address":"ephemeral.helpers_os_get_env`)) {
		resp.Error = fmt.Errorf("ephemeral value or resource address found in state")
	}
}

func TestOsGetEnvEphemeralResource(t *testing.T) {
	t.Setenv("HELPERS_TEST_EPHEMERAL_PRESENT", "synthetic-present")
	t.Setenv("HELPERS_TEST_EPHEMERAL_EMPTY", "")
	t.Setenv("HELPERS_TEST_EPHEMERAL_MISSING", "")
	t.Setenv("HELPERS_TEST_EPHEMERAL_TRANSIENT", syntheticTransientEphemeralValue)
	if err := os.Unsetenv("HELPERS_TEST_EPHEMERAL_MISSING"); err != nil {
		t.Fatal(err)
	}

	valuePrefix := syntheticTransientEphemeralValue[:len(syntheticTransientEphemeralValue)/2]
	valueSuffix := syntheticTransientEphemeralValue[len(syntheticTransientEphemeralValue)/2:]
	command := fmt.Sprintf(`test "$HELPERS_TEST_EPHEMERAL_TRANSIENT" = %q%q`, valuePrefix, valueSuffix)
	interpreter := `["sh", "-c"]`
	if runtime.GOOS == "windows" {
		command = fmt.Sprintf(`if ($env:HELPERS_TEST_EPHEMERAL_TRANSIENT -cne ('%s' + '%s')) { exit 1 }`, valuePrefix, valueSuffix)
		interpreter = `["PowerShell", "-Command"]`
	}

	// The echo provider deliberately persists only these synthetic test values.
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_10_0),
		},
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"helpers": providerserver.NewProtocol6WithError(NewProvider("test")()),
			"echo":    echoprovider.NewProviderServer(),
		},
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
ephemeral "helpers_os_get_env" "present" {
  name = "HELPERS_TEST_EPHEMERAL_PRESENT"
  fallback = "synthetic-fallback"
}
ephemeral "helpers_os_get_env" "empty" {
  name = "HELPERS_TEST_EPHEMERAL_EMPTY"
  fallback = "synthetic-fallback"
}
ephemeral "helpers_os_get_env" "fallback" {
  name = "HELPERS_TEST_EPHEMERAL_MISSING"
  fallback = "synthetic-fallback"
}
ephemeral "helpers_os_get_env" "missing" {
  name = "HELPERS_TEST_EPHEMERAL_MISSING"
}
ephemeral "helpers_os_get_env" "transient" {
  name = "HELPERS_TEST_EPHEMERAL_TRANSIENT"
}
provider "echo" {
  data = {
    # Assert Terraform recognizes sensitivity; only this synthetic value is declassified.
    present = nonsensitive(ephemeral.helpers_os_get_env.present.value)
    empty = ephemeral.helpers_os_get_env.empty.value
    fallback = ephemeral.helpers_os_get_env.fallback.value
    missing = ephemeral.helpers_os_get_env.missing.value
  }
}
resource "echo" "test" {}
resource "terraform_data" "transient_consumer" {
  provisioner "local-exec" {
    command = %q
    interpreter = %s
    environment = {
      HELPERS_TEST_EPHEMERAL_TRANSIENT = ephemeral.helpers_os_get_env.transient.value
    }
  }
}
`, command, interpreter),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{ephemeralPlanCheck{}},
			},
			ConfigStateChecks: []statecheck.StateCheck{
				ephemeralStateCheck{},
				statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("present"), knownvalue.StringExact("synthetic-present")),
				statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("empty"), knownvalue.StringExact("")),
				statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("fallback"), knownvalue.StringExact("synthetic-fallback")),
				statecheck.ExpectKnownValue("echo.test", tfjsonpath.New("data").AtMapKey("missing"), knownvalue.StringExact("")),
			},
		}},
	})
}
