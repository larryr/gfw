# gfw 0.3.0-dev target=routeros sha256=07cf75cc5f56fcb0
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
/ip address add address=203.0.113.2/24 interface=eth0 comment="gfw:addr-wan-203.0.113.2"
/ip address add address=10.0.10.1/24 interface=eth1 comment="gfw:addr-lan-10.0.10.1"
/ip address add address=192.0.2.1/24 interface=eth2 comment="gfw:addr-mgmt-192.0.2.1"

# --- address lists from aliases ---
/ip firewall address-list add list=gfw_mypc address=10.0.10.20 comment="gfw:alias-mypc"

# --- NAT (IPv4; IPv6 NAT is matrix no) ---
# r1 nat.gfw:22 allow >
/ip firewall nat add chain=srcnat in-interface=eth1 out-interface=eth0 action=masquerade comment="gfw:r1-snat"
# r2 nat.gfw:23 allow >
/ip firewall nat add chain=srcnat in-interface=eth1 out-interface=eth0 action=src-nat to-addresses=203.0.113.2 comment="gfw:r2-snat"
# r3 nat.gfw:24 allow >
/ip firewall nat add chain=dstnat in-interface=eth0 dst-address=203.0.113.2 protocol=tcp dst-port=443 action=dst-nat to-addresses=10.0.10.20 to-ports=443 comment="gfw:r3-dnat"
# r4 nat.gfw:25 allow >
/ip firewall nat add chain=dstnat in-interface=eth0 dst-address=203.0.113.2 protocol=tcp dst-port=8080 action=dst-nat to-addresses=10.0.10.20 to-ports=80 comment="gfw:r4-dnat"

# --- filter: deny, then allow, then established, then default ---
/ip firewall filter add chain=input connection-state=invalid action=drop comment="gfw:invalid-input"
/ip firewall filter add chain=output connection-state=invalid action=drop comment="gfw:invalid-output"
/ip firewall filter add chain=forward connection-state=invalid action=drop comment="gfw:invalid-forward"
# r1 nat.gfw:22 allow >
/ip firewall filter add chain=forward in-interface=eth1 out-interface=eth0 action=accept comment="gfw:r1"
# r2 nat.gfw:23 allow >
/ip firewall filter add chain=forward in-interface=eth1 out-interface=eth0 action=accept comment="gfw:r2"
# r3 nat.gfw:24 allow >
/ip firewall filter add chain=forward in-interface=eth0 dst-address=10.0.10.20 protocol=tcp dst-port=443 action=accept comment="gfw:r3"
# r4 nat.gfw:25 allow >
/ip firewall filter add chain=forward in-interface=eth0 dst-address=10.0.10.20 protocol=tcp dst-port=80 action=accept comment="gfw:r4"
# r5 nat.gfw:26 allow >
/ip firewall filter add chain=input protocol=tcp dst-port=22 action=accept comment="gfw:r5"
/ip firewall filter add chain=input connection-state=established,related action=accept comment="gfw:est-input"
/ip firewall filter add chain=output connection-state=established,related action=accept comment="gfw:est-output"
/ip firewall filter add chain=forward connection-state=established,related action=accept comment="gfw:est-forward"
/ip firewall filter add chain=input action=reject comment="gfw:default"
/ip firewall filter add chain=output action=reject comment="gfw:default"
/ip firewall filter add chain=forward action=reject comment="gfw:default"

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
# r5 nat.gfw:26 allow >
/ipv6 firewall filter add chain=input protocol=tcp dst-port=22 action=accept comment="gfw:r5"
/ipv6 firewall filter add chain=input connection-state=established,related action=accept comment="gfw:est-input"
/ipv6 firewall filter add chain=output connection-state=established,related action=accept comment="gfw:est-output"
/ipv6 firewall filter add chain=forward connection-state=established,related action=accept comment="gfw:est-forward"
/ipv6 firewall filter add chain=input action=drop comment="gfw:default"
/ipv6 firewall filter add chain=output action=drop comment="gfw:default"
/ipv6 firewall filter add chain=forward action=drop comment="gfw:default"

# --- routes ---
/ip route add dst-address=0.0.0.0/0 gateway=203.0.113.1 comment="gfw:rt1"
