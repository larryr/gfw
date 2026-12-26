package vm

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CloudInitFiles is the NoCloud seed payload for the Linux guest.
type CloudInitFiles struct {
	UserData      string
	MetaData      string
	NetworkConfig string
}

// LinuxCloudInit renders cloud-init for MAC-pinned eth0/eth1/eth2 names.
func LinuxCloudInit(sshPubKey string) CloudInitFiles {
	user := fmt.Sprintf(`#cloud-config
hostname: gfw-linux
manage_etc_hosts: true
ssh_pwauth: false
disable_root: false
users:
  - name: %s
    gecos: gfw lab
    sudo: ALL=(ALL) NOPASSWD:ALL
    groups: [sudo]
    shell: /bin/bash
    lock_passwd: true
    ssh_authorized_keys:
      - %s
runcmd:
  - [ sh, -c, "sysctl -w net.ipv4.ip_forward=1 net.ipv6.conf.all.forwarding=1 || true" ]
  - [ sh, -c, "command -v nft && command -v ip" ]
`, SSHUserLinux, strings.TrimSpace(sshPubKey))

	meta := `instance-id: gfw-linux-lab
local-hostname: gfw-linux
`

	net := fmt.Sprintf(`version: 2
ethernets:
  wan:
    match:
      macaddress: "%s"
    set-name: %s
    dhcp4: false
    dhcp6: false
    accept-ra: false
  lan:
    match:
      macaddress: "%s"
    set-name: %s
    dhcp4: false
    dhcp6: false
    accept-ra: false
  mgmt:
    match:
      macaddress: "%s"
    set-name: %s
    dhcp4: false
    dhcp6: false
    accept-ra: false
  inet:
    match:
      macaddress: "%s"
    set-name: %s
    dhcp4: true
    dhcp6: false
`, MACWAN, LinuxWAN, MACLAN, LinuxLAN, MACMgmt, LinuxMGMT, MACInet, LinuxInet)

	return CloudInitFiles{UserData: user, MetaData: meta, NetworkConfig: net}
}

// WriteCloudInit writes the three seed files into dir.
func WriteCloudInit(dir string, files CloudInitFiles) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	pairs := []struct {
		name, body string
	}{
		{"user-data", files.UserData},
		{"meta-data", files.MetaData},
		{"network-config", files.NetworkConfig},
	}
	for _, p := range pairs {
		if err := os.WriteFile(filepath.Join(dir, p.name), []byte(p.body), 0644); err != nil {
			return err
		}
	}
	return nil
}

// BuildSeedISO runs cloud-localds (or genisoimage fallback).
func BuildSeedISO(seedDir, isoPath string) error {
	user := filepath.Join(seedDir, "user-data")
	meta := filepath.Join(seedDir, "meta-data")
	net := filepath.Join(seedDir, "network-config")
	if bin, err := exec.LookPath("cloud-localds"); err == nil {
		cmd := exec.Command(bin, "-N", net, isoPath, user, meta)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("cloud-localds: %v\n%s", err, out)
		}
		return nil
	}
	if bin, err := exec.LookPath("genisoimage"); err == nil {
		cmd := exec.Command(bin, "-output", isoPath, "-volid", "cidata", "-joliet", "-rock",
			user, meta, net)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("genisoimage: %v\n%s", err, out)
		}
		return nil
	}
	return fmt.Errorf("need cloud-localds or genisoimage to build NoCloud seed")
}
