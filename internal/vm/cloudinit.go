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

// CloudNIC is one MAC-pinned guest interface for cloud-init.
type CloudNIC struct {
	Key    string
	MAC    string
	IfName string
	DHCP   bool
}

// LinuxCloudInit renders cloud-init for MAC-pinned eth0/eth1/eth2 names.
func LinuxCloudInit(sshPubKey string) CloudInitFiles {
	return LinuxCloudInitNode("gfw-linux", "gfw-linux-lab", sshPubKey, []CloudNIC{
		{Key: "wan", MAC: MACWAN, IfName: LinuxWAN},
		{Key: "lan", MAC: MACLAN, IfName: LinuxLAN},
		{Key: "mgmt", MAC: MACMgmt, IfName: LinuxMGMT},
		{Key: "inet", MAC: MACInet, IfName: LinuxInet, DHCP: true},
	})
}

// LinuxCloudInitNode renders cloud-init for an arbitrary NIC list.
func LinuxCloudInitNode(hostname, instanceID, sshPubKey string, nics []CloudNIC) CloudInitFiles {
	user := fmt.Sprintf(`#cloud-config
hostname: %s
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
`, hostname, SSHUserLinux, strings.TrimSpace(sshPubKey))

	meta := fmt.Sprintf("instance-id: %s\nlocal-hostname: %s\n", instanceID, hostname)

	var b strings.Builder
	b.WriteString("version: 2\nethernets:\n")
	for _, n := range nics {
		dhcp4 := "false"
		if n.DHCP {
			dhcp4 = "true"
		}
		fmt.Fprintf(&b, "  %s:\n    match:\n      macaddress: %q\n    set-name: %s\n    dhcp4: %s\n    dhcp6: false\n    accept-ra: false\n",
			n.Key, n.MAC, n.IfName, dhcp4)
	}
	return CloudInitFiles{UserData: user, MetaData: meta, NetworkConfig: b.String()}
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
