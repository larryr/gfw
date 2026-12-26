# gfw 0.3.0-dev target=routeros sha256=acf815ca9ecc200d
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
/ipv6 address add address=2001:db8:1::2/64 interface=eth0 advertise=no comment="gfw:addr-wan-2001:db8:1::2"
/interface vlan add name=lan vlan-id=10 interface=eth1 comment="gfw:iface-lan"
/ip address add address=10.0.10.1/24 interface=lan comment="gfw:addr-lan-10.0.10.1"
/ipv6 address add address=2001:db8:10::1/64 interface=lan advertise=no comment="gfw:addr-lan-2001:db8:10::1"
/ip address add address=192.0.2.1/24 interface=eth2 comment="gfw:addr-mgmt-192.0.2.1"

# --- address lists from aliases ---
/ip firewall address-list add list=gfw_mypc address=10.0.10.20 comment="gfw:alias-mypc"
/ipv6 firewall address-list add list=gfw_mypc6 address=2001:db8:10::20 comment="gfw:alias-mypc6"
/ip firewall address-list add list=gfw_servers address=10.0.10.20 comment="gfw:alias-servers"
/ip firewall address-list add list=gfw_servers address=10.0.10.30-10.0.10.40 comment="gfw:alias-servers"

# --- NAT (IPv4; IPv6 NAT is matrix no) ---
# r1 dualstack.gfw:27 allow >
/ip firewall nat add chain=srcnat out-interface=eth0 src-address=10.0.10.0/24 action=masquerade comment="gfw:r1-snat"
# r6 dualstack.gfw:31 allow >
/ip firewall nat add chain=dstnat dst-address=203.0.113.2 protocol=tcp dst-port=443 action=dst-nat to-addresses=10.0.10.20 to-ports=443 comment="gfw:r6-dnat"

# --- filter: deny, then allow, then established, then default ---
/ip firewall filter add chain=input connection-state=invalid action=drop comment="gfw:invalid-input"
/ip firewall filter add chain=output connection-state=invalid action=drop comment="gfw:invalid-output"
/ip firewall filter add chain=forward connection-state=invalid action=drop comment="gfw:invalid-forward"
# r11 dualstack.gfw:34 drop >
/ip firewall filter add chain=output dst-address=10.0.10.66 action=drop log=yes log-prefix="gfw" comment="gfw:r11"
# r11 dualstack.gfw:34 drop >
/ip firewall filter add chain=forward dst-address=10.0.10.66 action=drop log=yes log-prefix="gfw" comment="gfw:r11"
# r1 dualstack.gfw:27 allow >
/ip firewall filter add chain=forward out-interface=eth0 src-address=10.0.10.0/24 action=accept log=yes log-prefix="gfw" comment="gfw:r1"
# r2 dualstack.gfw:28 allow >
/ip firewall filter add chain=forward in-interface=lan out-interface=eth0 action=accept log=yes log-prefix="gfw" comment="gfw:r2"
# r5 dualstack.gfw:30 allow >
/ip firewall filter add chain=input protocol=tcp dst-port=22 action=accept log=yes log-prefix="gfw" comment="gfw:r5"
# r6 dualstack.gfw:31 allow >
/ip firewall filter add chain=output dst-address=10.0.10.20 protocol=tcp dst-port=443 action=accept log=yes log-prefix="gfw" comment="gfw:r6"
# r6 dualstack.gfw:31 allow >
/ip firewall filter add chain=forward dst-address=10.0.10.20 protocol=tcp dst-port=443 action=accept log=yes log-prefix="gfw" comment="gfw:r6"
# r7 dualstack.gfw:32 allow >
/ip firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=udp dst-port=80-90 action=accept log=yes log-prefix="gfw" comment="gfw:r7"
# r9 dualstack.gfw:33 allow >
/ip firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=tcp dst-port=80,443,8000-8010 action=accept log=yes log-prefix="gfw" comment="gfw:r9"
# r12 dualstack.gfw:36 allow >
/ip firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=tcp dst-port=22 action=accept log=yes log-prefix="gfw" comment="gfw:r12"
# r14 dualstack.gfw:37 allow >
/ip firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=tcp dst-port=25 action=accept log=yes log-prefix="gfw" comment="gfw:r14"
/ip firewall filter add chain=input connection-state=established,related action=accept comment="gfw:est-input"
/ip firewall filter add chain=output connection-state=established,related action=accept comment="gfw:est-output"
/ip firewall filter add chain=forward connection-state=established,related action=accept comment="gfw:est-forward"
/ip firewall filter add chain=input action=drop log=yes log-prefix="gfw" comment="gfw:default"
/ip firewall filter add chain=output action=drop log=yes log-prefix="gfw" comment="gfw:default"
/ip firewall filter add chain=forward action=drop log=yes log-prefix="gfw" comment="gfw:default"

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
# r3 dualstack.gfw:28 allow >
/ipv6 firewall filter add chain=forward in-interface=lan out-interface=eth0 action=accept log=yes log-prefix="gfw" comment="gfw:r3"
# r4 dualstack.gfw:29 allow >
/ipv6 firewall filter add chain=forward out-interface=eth0 src-address=2001:db8:10::20 action=accept log=yes log-prefix="gfw" comment="gfw:r4"
# r5 dualstack.gfw:30 allow >
/ipv6 firewall filter add chain=input protocol=tcp dst-port=22 action=accept log=yes log-prefix="gfw" comment="gfw:r5"
# r8 dualstack.gfw:32 allow >
/ipv6 firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=udp dst-port=80-90 action=accept log=yes log-prefix="gfw" comment="gfw:r8"
# r10 dualstack.gfw:33 allow >
/ipv6 firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=tcp dst-port=80,443,8000-8010 action=accept log=yes log-prefix="gfw" comment="gfw:r10"
# r13 dualstack.gfw:36 allow >
/ipv6 firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=tcp dst-port=22 action=accept log=yes log-prefix="gfw" comment="gfw:r13"
# r15 dualstack.gfw:37 allow >
/ipv6 firewall filter add chain=forward in-interface=lan out-interface=eth0 protocol=tcp dst-port=25 action=accept log=yes log-prefix="gfw" comment="gfw:r15"
/ipv6 firewall filter add chain=input connection-state=established,related action=accept comment="gfw:est-input"
/ipv6 firewall filter add chain=output connection-state=established,related action=accept comment="gfw:est-output"
/ipv6 firewall filter add chain=forward connection-state=established,related action=accept comment="gfw:est-forward"
/ipv6 firewall filter add chain=input action=drop log=yes log-prefix="gfw" comment="gfw:default"
/ipv6 firewall filter add chain=output action=drop log=yes log-prefix="gfw" comment="gfw:default"
/ipv6 firewall filter add chain=forward action=drop log=yes log-prefix="gfw" comment="gfw:default"

# --- routes ---
/ip route add dst-address=0.0.0.0/0 gateway=203.0.113.1 comment="gfw:rt1"
/ipv6 route add dst-address=::/0 gateway=2001:db8:1::1 comment="gfw:rt2"
/ip route add dst-address=10.9.0.0/16 gateway=10.0.10.254 distance=10 comment="gfw:rt3"

# native routeros passthrough
/ip firewall filter add chain=input protocol=tcp dst-port=1792 action=accept comment="gfw:native"
