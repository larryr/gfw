# gfw 0.3.0-dev target=routeros sha256=9f0abeb3d763fd9d
# Idempotent import: /import file=gfw.rsc
# gfw-owned objects carry comment=gfw:<id> and are replaced as a set.
# /import is not fully atomic; export before import for rollback.

# --- remove previous gfw-owned objects ---
/ip firewall filter remove [find comment~"^gfw:"]
/ipv6 firewall filter remove [find comment~"^gfw:"]
/ip firewall nat remove [find comment~"^gfw:"]
/ipv6 firewall nat remove [find comment~"^gfw:"]
/ip firewall address-list remove [find comment~"^gfw:"]
/ipv6 firewall address-list remove [find comment~"^gfw:"]
/ip route remove [find comment~"^gfw:"]
/ipv6 route remove [find comment~"^gfw:"]
/ip address remove [find comment~"^gfw:"]
/ipv6 address remove [find comment~"^gfw:"]
/interface vlan remove [find comment~"^gfw:"]

# --- forwarding ---
/ip settings set ip-forward=yes
/ipv6 settings set forward=yes

# --- interfaces, VLANs, addresses ---
/ipv6 address add address=2001:db8:1::2/64 interface=eth0 advertise=no comment="gfw:addr-wan-2001:db8:1::2"
/ipv6 address add address=2001:db8:10::1/64 interface=eth1 advertise=no comment="gfw:addr-lan-2001:db8:10::1"
/ipv6 address add address=2001:db8:2::1/64 interface=eth2 advertise=no comment="gfw:addr-mgmt-2001:db8:2::1"

# --- address lists from aliases ---
/ipv6 firewall address-list add list=gfw_mypc6 address=2001:db8:10::20 comment="gfw:alias-mypc6"

# --- NAT (IPv4; IPv6 NAT is matrix no) ---

# --- filter: deny, then allow, then established, then default ---
/ip firewall filter add chain=input connection-state=invalid action=drop comment="gfw:invalid-input"
/ip firewall filter add chain=output connection-state=invalid action=drop comment="gfw:invalid-output"
/ip firewall filter add chain=forward connection-state=invalid action=drop comment="gfw:invalid-forward"
# r2 ipv6.gfw:23 allow >
/ip firewall filter add chain=input protocol=tcp dst-port=22 action=accept comment="gfw:r2"
/ip firewall filter add chain=input connection-state=established,related action=accept comment="gfw:est-input"
/ip firewall filter add chain=output connection-state=established,related action=accept comment="gfw:est-output"
/ip firewall filter add chain=forward connection-state=established,related action=accept comment="gfw:est-forward"
/ip firewall filter add chain=input action=drop comment="gfw:default"
/ip firewall filter add chain=output action=drop comment="gfw:default"
/ip firewall filter add chain=forward action=drop comment="gfw:default"

/ipv6 firewall filter add chain=input connection-state=invalid action=drop comment="gfw:invalid-input"
/ipv6 firewall filter add chain=output connection-state=invalid action=drop comment="gfw:invalid-output"
/ipv6 firewall filter add chain=forward connection-state=invalid action=drop comment="gfw:invalid-forward"
/ipv6 firewall filter add chain=input protocol=icmpv6 icmp-options=133:0-255 action=accept comment="gfw:nd-rs-input"
/ipv6 firewall filter add chain=input protocol=icmpv6 icmp-options=134:0-255 action=accept comment="gfw:nd-ra-input"
/ipv6 firewall filter add chain=input protocol=icmpv6 icmp-options=135:0-255 action=accept comment="gfw:nd-ns-input"
/ipv6 firewall filter add chain=input protocol=icmpv6 icmp-options=136:0-255 action=accept comment="gfw:nd-na-input"
/ipv6 firewall filter add chain=output protocol=icmpv6 icmp-options=133:0-255 action=accept comment="gfw:nd-rs-output"
/ipv6 firewall filter add chain=output protocol=icmpv6 icmp-options=134:0-255 action=accept comment="gfw:nd-ra-output"
/ipv6 firewall filter add chain=output protocol=icmpv6 icmp-options=135:0-255 action=accept comment="gfw:nd-ns-output"
/ipv6 firewall filter add chain=output protocol=icmpv6 icmp-options=136:0-255 action=accept comment="gfw:nd-na-output"
/ipv6 firewall filter add chain=forward protocol=icmpv6 icmp-options=133:0-255 action=accept comment="gfw:nd-rs-forward"
/ipv6 firewall filter add chain=forward protocol=icmpv6 icmp-options=134:0-255 action=accept comment="gfw:nd-ra-forward"
/ipv6 firewall filter add chain=forward protocol=icmpv6 icmp-options=135:0-255 action=accept comment="gfw:nd-ns-forward"
/ipv6 firewall filter add chain=forward protocol=icmpv6 icmp-options=136:0-255 action=accept comment="gfw:nd-na-forward"
# r3 ipv6.gfw:24 drop >
/ipv6 firewall filter add chain=input protocol=icmpv6 action=drop comment="gfw:r3"
# r3 ipv6.gfw:24 drop >
/ipv6 firewall filter add chain=output protocol=icmpv6 action=drop comment="gfw:r3"
# r3 ipv6.gfw:24 drop >
/ipv6 firewall filter add chain=forward protocol=icmpv6 action=drop comment="gfw:r3"
# r1 ipv6.gfw:22 allow >
/ipv6 firewall filter add chain=forward out-interface=eth0 src-address=2001:db8:10::20 action=accept comment="gfw:r1"
# r2 ipv6.gfw:23 allow >
/ipv6 firewall filter add chain=input protocol=tcp dst-port=22 action=accept comment="gfw:r2"
/ipv6 firewall filter add chain=input connection-state=established,related action=accept comment="gfw:est-input"
/ipv6 firewall filter add chain=output connection-state=established,related action=accept comment="gfw:est-output"
/ipv6 firewall filter add chain=forward connection-state=established,related action=accept comment="gfw:est-forward"
/ipv6 firewall filter add chain=input action=drop comment="gfw:default"
/ipv6 firewall filter add chain=output action=drop comment="gfw:default"
/ipv6 firewall filter add chain=forward action=drop comment="gfw:default"

# --- routes ---
/ipv6 route add dst-address=::/0 gateway=2001:db8:1::1 comment="gfw:rt1"
