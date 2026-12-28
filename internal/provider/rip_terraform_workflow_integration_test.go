//go:build integration

package provider

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRIPResourcesTerraformCLIWorkflow(t *testing.T) {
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
resource "rtl930x_rip_process" "global" {}
resource "rtl930x_rip_network" "test_net" {
  prefix     = "192.0.2.0/24"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_default_metric" "redistributed" {
  metric     = 7
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_version" "explicit" {
  version    = 1
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_neighbor" "test_peer" {
  address    = "192.0.2.1"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_passive_interface" "vlan1" {
  interface  = "Vlan1"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_redistribute_connected" "connected" {
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_redistribute_static" "static" {
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_redistribution" "bgp" {
  source     = "bgp"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_redistribution" "kernel" {
  source     = "kernel"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_redistribution" "isis" {
  source     = "isis"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_redistribution" "ospf" {
  source     = "ospf"
  process_id = 65000
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_interface_version" "send" {
  interface  = "Vlan1"
  direction  = "send"
  version    = "1-compatible"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_interface_version" "receive" {
  interface  = "Vlan1"
  direction  = "receive"
  version    = "2"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_interface_option" "send_packets_disabled" {
  interface  = "Vlan1"
  option     = "send-packet-disabled"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_interface_option" "receive_packets_disabled" {
  interface  = "Vlan1"
  option     = "receive-packet-disabled"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_interface_option" "split_horizon_disabled" {
  interface  = "Vlan1"
  option     = "split-horizon-disabled"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_interface_option" "authentication_md5" {
  interface  = "Vlan1"
  option     = "authentication-md5"
  depends_on = [rtl930x_rip_process.global]
}
resource "rtl930x_rip_interface_option" "aggregate_address" {
  interface  = "Vlan1"
  option     = "aggregate-address"
  prefix     = "192.0.2.0/24"
  depends_on = [rtl930x_rip_process.global]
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
	if output := runTerraform("apply", "-auto-approve", "-no-color"); !strings.Contains(output, "Apply complete! Resources: 19 added") {
		t.Fatalf("unexpected apply output:\n%s", output)
	}
	wantOptions := []string{"no ip rip send-packet", "no ip rip receive-packet", "no ip rip split-horizon", "ip rip authentication mode md5", "ip rip aggregate-address 192.0.2.0/24"}
	gotOptions := fixture.ripVLAN1OptionSnapshot()
	wantRedistributions := []string{"redistribute bgp", "redistribute kernel", "redistribute isis", "redistribute ospf 65000"}
	gotRedistributions := fixture.ripRedistributionSnapshot()
	if !fixture.ripProcessSnapshot() || len(fixture.ripNetworkSnapshot()) != 1 || len(fixture.ripNeighborSnapshot()) != 1 || fixture.ripDefaultMetricSnapshot() != 7 || fixture.ripVersionSnapshot() != 1 || !fixture.ripPassiveVLAN1Snapshot() || !fixture.ripRedistributeConnectedSnapshot() || !fixture.ripRedistributeStaticSnapshot() || fixture.ripVLAN1InterfaceVersionSnapshot("send") != "1-compatible" || fixture.ripVLAN1InterfaceVersionSnapshot("receive") != "2" || len(gotOptions) != len(wantOptions) || len(gotRedistributions) != len(wantRedistributions) {
		t.Fatalf("RIP state after Terraform apply: process=%t networks=%v neighbors=%v default_metric=%d version=%d passive_vlan1=%t redistribute_connected=%t redistribute_static=%t send_version=%s receive_version=%s options=%v", fixture.ripProcessSnapshot(), fixture.ripNetworkSnapshot(), fixture.ripNeighborSnapshot(), fixture.ripDefaultMetricSnapshot(), fixture.ripVersionSnapshot(), fixture.ripPassiveVLAN1Snapshot(), fixture.ripRedistributeConnectedSnapshot(), fixture.ripRedistributeStaticSnapshot(), fixture.ripVLAN1InterfaceVersionSnapshot("send"), fixture.ripVLAN1InterfaceVersionSnapshot("receive"), gotOptions)
	}
	for _, redistribution := range wantRedistributions {
		if !containsString(gotRedistributions, redistribution) {
			t.Fatalf("RIP redistribution %q missing from %v", redistribution, gotRedistributions)
		}
	}
	for _, option := range wantOptions {
		if !containsString(gotOptions, option) {
			t.Fatalf("RIP interface option %q missing from %v", option, gotOptions)
		}
	}
	if output := runTerraform("plan", "-detailed-exitcode", "-no-color"); !strings.Contains(output, "No changes.") {
		t.Fatalf("refresh plan was not empty:\n%s", output)
	}

	terraformImports := []struct {
		address  string
		importID string
	}{
		{address: "rtl930x_rip_network.test_net", importID: "192.0.2.0/24"},
		{address: "rtl930x_rip_default_metric.redistributed", importID: "7"},
		{address: "rtl930x_rip_version.explicit", importID: "1"},
		{address: "rtl930x_rip_neighbor.test_peer", importID: "192.0.2.1"},
		{address: "rtl930x_rip_passive_interface.vlan1", importID: "Vlan1"},
		{address: "rtl930x_rip_redistribute_connected.connected", importID: "connected"},
		{address: "rtl930x_rip_redistribute_static.static", importID: "static"},
		{address: "rtl930x_rip_redistribution.bgp", importID: "bgp"},
		{address: "rtl930x_rip_redistribution.kernel", importID: "kernel"},
		{address: "rtl930x_rip_redistribution.isis", importID: "isis"},
		{address: "rtl930x_rip_redistribution.ospf", importID: "ospf|65000"},
		{address: "rtl930x_rip_interface_version.send", importID: "Vlan1|send|1-compatible"},
		{address: "rtl930x_rip_interface_version.receive", importID: "Vlan1|receive|2"},
		{address: "rtl930x_rip_interface_option.send_packets_disabled", importID: "Vlan1|send-packet-disabled"},
		{address: "rtl930x_rip_interface_option.receive_packets_disabled", importID: "Vlan1|receive-packet-disabled"},
		{address: "rtl930x_rip_interface_option.split_horizon_disabled", importID: "Vlan1|split-horizon-disabled"},
		{address: "rtl930x_rip_interface_option.authentication_md5", importID: "Vlan1|authentication-md5"},
		{address: "rtl930x_rip_interface_option.aggregate_address", importID: "Vlan1|aggregate-address|192.0.2.0/24"},
	}
	for _, item := range terraformImports {
		runTerraform("state", "rm", item.address)
	}
	if !fixture.ripProcessSnapshot() || len(fixture.ripNetworkSnapshot()) != 1 || len(fixture.ripNeighborSnapshot()) != 1 || fixture.ripDefaultMetricSnapshot() != 7 || fixture.ripVersionSnapshot() != 1 || !fixture.ripPassiveVLAN1Snapshot() || !fixture.ripRedistributeConnectedSnapshot() || !fixture.ripRedistributeStaticSnapshot() || len(fixture.ripRedistributionSnapshot()) != len(wantRedistributions) || fixture.ripVLAN1InterfaceVersionSnapshot("send") != "1-compatible" || fixture.ripVLAN1InterfaceVersionSnapshot("receive") != "2" || len(fixture.ripVLAN1OptionSnapshot()) != len(wantOptions) {
		t.Fatal("terraform state rm changed remote RIP configuration")
	}
	for _, item := range terraformImports {
		runTerraform("import", "-no-color", item.address, item.importID)
	}
	if output := runTerraform("plan", "-detailed-exitcode", "-no-color"); !strings.Contains(output, "No changes.") {
		t.Fatalf("plan after import was not empty:\n%s", output)
	}
	if output := runTerraform("destroy", "-auto-approve", "-no-color"); !strings.Contains(output, "Destroy complete! Resources: 19 destroyed") {
		t.Fatalf("unexpected destroy output:\n%s", output)
	}
	if fixture.ripProcessSnapshot() || len(fixture.ripNetworkSnapshot()) != 0 || len(fixture.ripNeighborSnapshot()) != 0 || fixture.ripDefaultMetricSnapshot() != 0 || fixture.ripVersionSnapshot() != 0 || fixture.ripPassiveVLAN1Snapshot() || fixture.ripRedistributeConnectedSnapshot() || fixture.ripRedistributeStaticSnapshot() || len(fixture.ripRedistributionSnapshot()) != 0 || fixture.ripVLAN1InterfaceVersionSnapshot("send") != "" || fixture.ripVLAN1InterfaceVersionSnapshot("receive") != "" || len(fixture.ripVLAN1OptionSnapshot()) != 0 {
		t.Fatalf("RIP configuration remained after Terraform destroy: process=%t networks=%v neighbors=%v default_metric=%d version=%d passive_vlan1=%t redistribute_connected=%t redistribute_static=%t redistributions=%v send_version=%s receive_version=%s options=%v", fixture.ripProcessSnapshot(), fixture.ripNetworkSnapshot(), fixture.ripNeighborSnapshot(), fixture.ripDefaultMetricSnapshot(), fixture.ripVersionSnapshot(), fixture.ripPassiveVLAN1Snapshot(), fixture.ripRedistributeConnectedSnapshot(), fixture.ripRedistributeStaticSnapshot(), fixture.ripRedistributionSnapshot(), fixture.ripVLAN1InterfaceVersionSnapshot("send"), fixture.ripVLAN1InterfaceVersionSnapshot("receive"), fixture.ripVLAN1OptionSnapshot())
	}
}
