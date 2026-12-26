package vm

import (
	"fmt"
	"strings"
	"time"
)

// ProvisionCHR completes first boot over serial: password, mgmt IP, SSH.
func ProvisionCHR(s *Serial, timeout time.Duration) error {
	return ProvisionCHRMgmt(s, timeout, DUTMGMT4, CHRMGMT)
}

// ProvisionCHRMgmt provisions CHR with a chosen management address and iface.
func ProvisionCHRMgmt(s *Serial, timeout time.Duration, mgmtIP, mgmtIf string) error {
	if s == nil {
		return fmt.Errorf("CHR serial console missing")
	}
	if mgmtIP == "" {
		mgmtIP = DUTMGMT4
	}
	if mgmtIf == "" {
		mgmtIf = CHRMGMT
	}
	deadline := time.Now().Add(timeout)
	if err := waitAny(s, []string{"Login:", "login:"}, time.Until(deadline)); err != nil {
		// Some builds print the banner then Login.
		if err2 := s.WaitFor("MikroTik", 5*time.Second); err2 != nil {
			return err
		}
		if err := s.WaitFor("Login:", time.Until(deadline)); err != nil {
			return err
		}
	}
	if err := s.Send("admin\r"); err != nil {
		return err
	}
	// Empty password, license prompt, or forced password change.
	time.Sleep(500 * time.Millisecond)
	snap := s.Snapshot()
	if strings.Contains(snap, "Password:") || strings.Contains(s.Snapshot(), "password:") {
		_ = s.Send("\r")
	}
	_ = waitAny(s, []string{"] >", "new password", "License", "software license"}, 30*time.Second)
	snap = s.Snapshot()
	low := strings.ToLower(snap)
	if strings.Contains(low, "license") {
		_ = s.Send("n\r")
		_ = waitAny(s, []string{"] >", "new password"}, 20*time.Second)
	}
	if strings.Contains(strings.ToLower(s.Snapshot()), "new password") {
		_ = s.Send(CHRPassword + "\r")
		_ = s.WaitFor("repeat", 10*time.Second)
		_ = s.Send(CHRPassword + "\r")
	}
	if err := waitAny(s, []string{"] >"}, 30*time.Second); err != nil {
		return fmt.Errorf("CHR login failed: %w", err)
	}
	cmds := []string{
		`/user set admin password=` + CHRPassword,
		`/ip dhcp-client remove [find]`,
		`/ip address add address=` + mgmtIP + `/24 interface=` + mgmtIf + ` comment=gfw:bootstrap-mgmt`,
		`/ipv6 settings set disable-ipv6=no forward=yes`,
		`/ip service set ssh disabled=no`,
		`/ip firewall filter remove [find]`,
		`/ipv6 firewall filter remove [find]`,
		`/ip firewall nat remove [find]`,
	}
	for _, c := range cmds {
		if err := s.Send(c + "\r"); err != nil {
			return err
		}
		time.Sleep(400 * time.Millisecond)
	}
	if err := waitAny(s, []string{"] >"}, 15*time.Second); err != nil {
		return err
	}
	return nil
}

func waitAny(s *Serial, needles []string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		snap := s.Snapshot()
		for _, n := range needles {
			if strings.Contains(snap, n) {
				return nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("serial timeout waiting for %v; last:\n%s", needles, tail(s.Snapshot(), 1500))
}

// ImportCHR uploads gfw.rsc and imports it, requiring a clean success line.
func ImportCHR(t SSHTarget, localRSC string) (string, error) {
	if err := SCPTo(t, localRSC, "gfw.rsc"); err != nil {
		return "", err
	}
	out, err := SSH(t, `/import file-name=gfw.rsc`)
	if err != nil {
		// Older syntax fallback.
		out2, err2 := SSH(t, `/import gfw.rsc`)
		if err2 != nil {
			return out + out2, fmt.Errorf("CHR import failed: %v / %v\n%s\n%s", err, err2, out, out2)
		}
		out = out2
	}
	low := strings.ToLower(out)
	if strings.Contains(low, "syntax error") || strings.Contains(low, "failure:") || strings.Contains(low, "expected end of command") {
		return out, fmt.Errorf("CHR import reported errors:\n%s", out)
	}
	return out, nil
}

// CHRExport collects /export for artifacts.
func CHRExport(t SSHTarget) string {
	out, err := SSH(t, `/export`)
	if err != nil {
		return out + err.Error()
	}
	return out
}

// CountGFWComments counts gfw: tags after import (idempotence).
func CountGFWComments(export string) int {
	return strings.Count(export, "gfw:")
}
