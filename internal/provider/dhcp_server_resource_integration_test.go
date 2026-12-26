//go:build integration

package provider

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDHCPServerResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &dhcpServerResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, &dhcpServerModel{Enabled: types.BoolValue(true)}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || !fixture.dhcpServerEnabled() {
		t.Fatalf("create diagnostics: %v; DHCP server = %v", createResp.Diagnostics, fixture.dhcpServerEnabled())
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.dhcpServerEnabled() {
		t.Fatalf("delete diagnostics: %v; DHCP server = %v", deleteResp.Diagnostics, fixture.dhcpServerEnabled())
	}
}

func TestDHCPServerTerraformCLI(t *testing.T) {
	terraform, err := exec.LookPath("terraform")
	if err != nil {
		t.Skip("terraform CLI is not installed")
	}
	fixture := newDHCPExclusionFixture(t)
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not locate integration test source")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "../.."))
	tempDir := t.TempDir()
	pluginDir := filepath.Join(tempDir, "plugins")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pluginPath := filepath.Join(pluginDir, "terraform-provider-rtl930x")
	build := exec.Command("go", "build", "-o", pluginPath, ".")
	build.Dir = repoRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build provider: %v\n%s", err, output)
	}
	cliConfig := fmt.Sprintf(`provider_installation {
  dev_overrides {
    "registry.terraform.io/d3m0k1d/rtl930x" = %q
  }
  direct {}
}
`, pluginDir)
	cliConfigPath := filepath.Join(tempDir, "terraform.rc")
	if err := os.WriteFile(cliConfigPath, []byte(cliConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	mainTF := fmt.Sprintf(`terraform {
  required_providers {
    rtl930x = { source = "d3m0k1d/rtl930x" }
  }
}
provider "rtl930x" {
  hostname = "127.0.0.1"
  username = "fixture"
  password = "fixture"
  port     = %d
}
resource "rtl930x_dhcp_server" "test" {
  enabled = true
}
`, fixture.port)
	if err := os.WriteFile(filepath.Join(tempDir, "main.tf"), []byte(mainTF), 0o600); err != nil {
		t.Fatal(err)
	}
	terraformEnv := append(os.Environ(), "TF_CLI_CONFIG_FILE="+cliConfigPath, "TF_IN_AUTOMATION=1")
	runTerraform := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(terraform, append([]string{"-chdir=" + tempDir}, args...)...)
		cmd.Env = terraformEnv
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("terraform %s: %v\n%s", strings.Join(args, " "), err, output)
		}
		return string(output)
	}
	runTerraform("init", "-input=false", "-no-color")
	runTerraform("validate", "-no-color")
	if output := runTerraform("apply", "-auto-approve", "-no-color"); !strings.Contains(output, "Apply complete! Resources: 1 added") {
		t.Fatalf("unexpected apply output:\n%s", output)
	}
	if !fixture.dhcpServerEnabled() {
		t.Fatal("Terraform apply did not enable the local fixture")
	}
	if output := runTerraform("plan", "-detailed-exitcode", "-no-color"); !strings.Contains(output, "No changes.") {
		t.Fatalf("refresh plan was not empty:\n%s", output)
	}
	if output := runTerraform("destroy", "-auto-approve", "-no-color"); !strings.Contains(output, "Destroy complete! Resources: 1 destroyed") {
		t.Fatalf("unexpected destroy output:\n%s", output)
	}
	if fixture.dhcpServerEnabled() {
		t.Fatal("Terraform destroy did not disable the local fixture")
	}
}
