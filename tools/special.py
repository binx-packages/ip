"""
Writes special/table.bx, the networks with a meaning of their own, from the two
registries of IANA (RFC 6890) kept in tests/data. To take newer ones:

    curl -o tests/data/iana-ipv4.csv https://www.iana.org/assignments/iana-ipv4-special-registry/iana-ipv4-special-registry-1.csv
    curl -o tests/data/iana-ipv6.csv https://www.iana.org/assignments/iana-ipv6-special-registry/iana-ipv6-special-registry-1.csv
    python3 tools/special.py

A row that KINDS doesn't know stops it: somebody has to say what it is.
"""
import csv
import ipaddress
import pathlib
import re

ROOT = pathlib.Path(__file__).resolve().parent.parent

# What each row is, as a case of special/kind.bx.
KINDS = {
    "0.0.0.0/8": "ThisNetwork",
    "0.0.0.0/32": "Unspecified",
    "10.0.0.0/8": "Private",
    "100.64.0.0/10": "CarrierNat",
    "127.0.0.0/8": "Loopback",
    "169.254.0.0/16": "LinkLocal",
    "172.16.0.0/12": "Private",
    "192.0.0.0/24": "Protocol",
    "192.0.0.0/29": "Protocol",
    "192.0.0.8/32": "Protocol",
    "192.0.0.9/32": "Public",
    "192.0.0.10/32": "Public",
    "192.0.0.170/32": "Protocol",
    "192.0.0.171/32": "Protocol",
    "192.0.2.0/24": "Documentation",
    "192.31.196.0/24": "Public",
    "192.52.193.0/24": "Public",
    "192.88.99.0/24": "Tunnel",
    "192.88.99.2/32": "Tunnel",
    "192.168.0.0/16": "Private",
    "192.175.48.0/24": "Public",
    "198.18.0.0/15": "Benchmarking",
    "198.51.100.0/24": "Documentation",
    "203.0.113.0/24": "Documentation",
    "240.0.0.0/4": "Reserved",
    "255.255.255.255/32": "Broadcast",
    "::1/128": "Loopback",
    "::/128": "Unspecified",
    "::ffff:0.0.0.0/96": "Mapped",
    "64:ff9b::/96": "Translation",
    "64:ff9b:1::/48": "Translation",
    "100::/64": "Discard",
    "100:0:0:1::/64": "Discard",
    "2001::/23": "Protocol",
    "2001::/32": "Tunnel",
    "2001:1::1/128": "Public",
    "2001:1::2/128": "Public",
    "2001:1::3/128": "Public",
    "2001:2::/48": "Benchmarking",
    "2001:3::/32": "Public",
    "2001:4:112::/48": "Public",
    "2001:10::/28": "Protocol",
    "2001:20::/28": "Public",
    "2001:30::/28": "Public",
    "2001:db8::/32": "Documentation",
    "2002::/16": "Tunnel",
    "2620:4f:8000::/48": "Public",
    "3fff::/20": "Documentation",
    "5f00::/16": "SegmentRouting",
    "fc00::/7": "Private",
    "fe80::/10": "LinkLocal",
}

# Not in those registries, and special all the same.
MORE = [
    ("224.0.0.0/4", "Multicast", "Multicast", "RFC 5771"),
    ("::/0", "Reserved", "Not given out: only 2000::/3 is", "RFC 4291"),
    ("2000::/3", "Public", "", ""),
    ("fec0::/10", "Private", "Site-Local, deprecated", "RFC 3879"),
    ("ff00::/8", "Multicast", "Multicast", "RFC 4291"),
]


def rows():
    for version in (4, 6):
        for row in csv.DictReader(open(ROOT / f"tests/data/iana-ipv{version}.csv", newline="")):
            for block in row["Address Block"].split(","):
                network = ipaddress.ip_network(re.sub(r"\s*\[\d+\]", "", block).strip())
                key = str(network)
                if key not in KINDS:
                    raise SystemExit(f"{key} ({row['Name']}) is new: say in KINDS what it is")
                names = re.sub(r"[\[\]]", "", row["RFC"])
                yes = [re.sub(r"\s*\[\d+\]", "", row[c]) == "True" for c in ("Source", "Destination", "Forwardable", "Globally Reachable")]
                if (KINDS[key] == "Public") != yes[3] and key != "64:ff9b::/96":
                    raise SystemExit(f"{key}: Public and what IANA says about it differ")
                yield network, KINDS[key], row["Name"].strip('"'), names, yes
    for text, kind, name, rfc in MORE:
        multicast = kind == "Multicast"
        yield ipaddress.ip_network(text), kind, name, rfc, [False, multicast, multicast, kind == "Public"]


def number(n):
    n &= (1 << 64) - 1
    return str(n - (1 << 64)) if n >> 63 else str(n)


out = ["""/*
  table: the networks with a meaning of their own, from IANA's registries of
  special-purpose addresses, and multicast.

  Written by tools/special.py: don't edit it by hand.
*/

import special.{kind}

// Of each network the two halves of its address, its bits out of 128, and which
// row of ROWS says the rest. The largest come first, so the last one that has an
// address is the one that counts.
"""]
found = sorted(rows(), key=lambda r: (r[0].version, r[0].prefixlen, int(r[0].network_address)))
for version in (4, 6):
    out.append(f"let V{version} = [")
    lines = []
    for i, row in enumerate(found):
        if row[0].version == version:
            n = int(row[0].network_address)
            wide = row[0].prefixlen + (96 if version == 4 else 0)
            lines.append(f"  {number(n >> 64)}, {number(n)}, {wide}, {i}")
    out.append(",\n".join(lines) + "\n]\n")

# Most addresses start with 8 bits that no small network has.
for version in (4, 6):
    usual = [True] * 256
    for network, kind, *_ in found:
        if network.version == version and str(network) != "2000::/3":
            wide = network.max_prefixlen
            for first in range(int(network[0]) >> wide - 8, (int(network[-1]) >> wide - 8) + 1):
                usual[first] = version == 6 and str(network) == "::/0" and 0x20 <= first < 0x40 and usual[first]
    out.append(f"// A 1 for each way to start (8 bits) that has only usual addresses.")
    out.append(f'let USUAL_V{version} = "{"".join("1" if u else "0" for u in usual)}"\n')

out.append("let ROWS = [")
lines = []
for network, kind, name, rfc, yes in found:
    name = name.replace("Translat.", "Translation")
    flags = ", ".join(str(y).lower() for y in yes)
    lines.append(f'  kind.Row(kind.{kind}, "{name}", "{rfc}", {flags})')
out.append(",\n".join(lines) + "\n]")
(ROOT / "special/table.bx").write_text("\n".join(out) + "\n")
print(len(found), "networks")
