package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxCloudInitPinsMACsAndUser(t *testing.T) {
	files := LinuxCloudInit("ssh-ed25519 AAAATEST gfw-lab")
	if !strings.HasPrefix(files.UserData, "#cloud-config") {
		t.Fatal("user-data must start with #cloud-config")
	}
	if !strings.Contains(files.UserData, "name: gfw") {
		t.Fatal("missing gfw user")
	}
	if !strings.Contains(files.UserData, "ssh-ed25519 AAAATEST gfw-lab") {
		t.Fatal("missing ssh key")
	}
	if !strings.Contains(files.UserData, "command -v nft") {
		t.Fatal("guest must verify nftables")
	}
	for _, mac := range []string{MACWAN, MACLAN, MACMgmt, MACInet} {
		if !strings.Contains(files.NetworkConfig, mac) {
			t.Fatalf("network-config missing %s", mac)
		}
	}
	for _, name := range []string{LinuxWAN, LinuxLAN, LinuxMGMT, LinuxInet} {
		if !strings.Contains(files.NetworkConfig, "set-name: "+name) {
			t.Fatalf("network-config missing set-name %s", name)
		}
	}
}

func TestLinuxCloudInitNodeCustomNICs(t *testing.T) {
	files := LinuxCloudInitNode("gfw-home", "gfw-home-linux", "ssh-ed25519 AAAATEST gfw-lab", HomeLinuxCloudNICs())
	if !strings.Contains(files.MetaData, "gfw-home-linux") {
		t.Fatal("instance-id")
	}
	for _, n := range HomeLinuxCloudNICs() {
		if !strings.Contains(files.NetworkConfig, n.MAC) || !strings.Contains(files.NetworkConfig, "set-name: "+n.IfName) {
			t.Fatalf("missing nic %+v in %s", n, files.NetworkConfig)
		}
	}
}

func TestWriteCloudInit(t *testing.T) {
	dir := t.TempDir()
	files := LinuxCloudInit("ssh-ed25519 AAAA test")
	if err := WriteCloudInit(dir, files); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"user-data", "meta-data", "network-config"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}
