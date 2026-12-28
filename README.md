# ip

Addresses of IPv4 and IPv6, networks, and sets and tables of them, for [BinX](https://binx-lang.org). It answers questions like "is this visitor on our list?", "which country is this address in?" and "may my program connect there?". It only calculates: it connects to nothing and asks for no permission. In PHP these are `filter_var`, `ip2long` and Symfony's `IpUtils`.

```binx
import ip

let a = ip.address("192.168.1.10")
print(a.is_public())                                     // false
print(ip.network("192.168.0.0/16").contains(a))          // true

let office = ip.set(["203.0.113.0/24", "198.51.100.10-198.51.100.20", "2001:db8::/32"])
print(office.contains(ip.address("198.51.100.15")))      // true

let places = ip.table([
  ip.Entry(ip.network("203.0.113.0/24"), "Quebec"),
  ip.Entry(ip.network("203.0.113.64/26"), "Montreal")
])
print(places.get(ip.address("203.0.113.70")) ?? "?")     // Montreal
```

- **Strict**: an address is read as every other program reads it, or not at all. `010.0.0.1` is refused, because some programs take it for `8.0.0.1`.
- **Safe with what a visitor sends**: `is_public()` says whether a program may go to an address, and it sees through the ways to hide a private one.
- **Fast**: about 60 ns to find an address among 200,000 networks.
- **Checked against others**: the same answers as Go, Python and Node on thousands of random cases.

## Installing

```sh
binx add github.com/binx-packages/ip
```

It needs a BinX with private fields.

## Contents

- [Addresses](#addresses)
- [What an address is for](#what-an-address-is-for)
- [Fetching what a visitor asks for](#fetching-what-a-visitor-asks-for)
- [Networks](#networks)
- [Ranges](#ranges)
- [Sets](#sets)
- [Tables](#tables)
- [What counts as being in it](#what-counts-as-being-in-it)
- [Compared with Go, Rust and PHP](#compared-with-go-rust-and-php)
- [Speed](#speed)
- [How it works](#how-it-works)
- [Limits](#limits)
- [Tests](#tests)

## Addresses

```binx
let a = ip.address("2001:0DB8:0:0::1")
print(a.text())                                // 2001:db8::1
print(a.is_v6())                               // true
print(a.reverse_name().slice(0, 12) + "...")   // 1.0.0.0.0.0....
print(a == ip.address("2001:db8::1"))          // true
print((a.next() ?? a).text())                  // 2001:db8::2
```

`ip.address` fails with `Invalid`, and the message says what is wrong:

```binx
let a = ip.address("010.0.0.1") catch e {
  print(e.message)      // ip: "010.0.0.1" isn't an address: "010" starts with a 0, which some programs read as octal
  return
}
print(a.text())
```

| To make one | |
|---|---|
| `ip.address(text)` | `192.0.2.1`, `2001:db8::1`, `::ffff:192.0.2.1`, `fe80::1%eth0` |
| `ip.from_bytes(bytes)` | 4 bytes or 16, as they travel in a network |
| `ip.from_number(n)` | IPv4 from 0 to 4294967295, as PHP's `long2ip` |
| `ip.from_reverse_name(name)` | `1.2.0.192.in-addr.arpa`, the name that the DNS has for an address |
| `ip.host(text)` | What a browser goes to: see [below](#fetching-what-a-visitor-asks-for) |

| What it says | |
|---|---|
| `a.text()` | The usual form (RFC 5952): small letters, `::` for the longest run of zeros |
| `a.long_text()` | Every digit: `2001:0db8:0000:0000:0000:0000:0000:0001` |
| `a.bytes()`, `a.number()` | The other way around from the ones above. `number` is `none` for IPv6 |
| `a.reverse_name()` | The name to ask the DNS for its PTR record |
| `a.is_v4()`, `a.is_v6()`, `a.size()` | `size` is 32 or 128 bits |
| `a.zone()` | `eth0` of `fe80::1%eth0`, or `""` |

| Another one from it | |
|---|---|
| `a.next()`, `a.previous()`, `a.plus(n)` | `none` when there is no such address |
| `a.steps_to(b)` | How far `b` is, under 0 when it comes before. `none` when an Int can't say it |
| `a.is_mapped()`, `a.unmapped()`, `a.mapped()` | IPv4 written as IPv6, `::ffff:192.0.2.1`, and back |
| `a.with_zone("eth0")`, `a.without_zone()` | |
| `a.bits_and(b)`, `a.bits_or(b)`, `a.bits_not()` | Bit by bit |
| `a.network(24)`, `a.network_by_mask(m)`, `a.mask_bits()` | The network around it. `mask_bits` of `255.255.255.0` is 24 |
| `a.to(b)` | The [range](#ranges) from one to the other |

Addresses are equal with `==`. In a list they go in order with `list.sort_with(fn(a, b) => a.is_before(b))`; `a.compare(b)` gives a number under 0, 0, or over 0. IPv4 comes before IPv6. As the key of a Map, use `a.text()`.

**With a port**, an address is an endpoint:

```binx
let e = ip.endpoint("[2001:db8::1]:443")
print(e.address().text())                      // 2001:db8::1
print(e.port())                                // 443
print(ip.endpoint_of(ip.address("192.0.2.1"), 80).text())       // 192.0.2.1:80
```

## What an address is for

```binx
let a = ip.address("100.64.0.1")
print(a.is_public())                           // false
print(a.kind())                                // carrier-nat
match a.special() {
  some(s) -> print("{s.name}, {s.rfc}")        // Shared Address Space, RFC 6598
  none -> print("nothing special")
}
```

`a.is_public()` is true for an address that the whole internet reaches. The answer comes from the two registries of special addresses that IANA keeps, as of December 2026.

`a.kind()` is one of these. In a program write `ip.Private`, or its text in quotes:

| Kind | Addresses |
|---|---|
| `"public"` | All the others |
| `"private"` | `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`, `fec0::/10` |
| `"loopback"` | This computer: `127.0.0.0/8`, `::1` |
| `"link-local"` | This cable or Wi-Fi: `169.254.0.0/16`, `fe80::/10`. Clouds hand out a server's keys at `169.254.169.254` |
| `"carrier-nat"` | Between a provider and its clients: `100.64.0.0/10` |
| `"multicast"`, `"broadcast"` | Many computers at once: `224.0.0.0/4`, `ff00::/8`; `255.255.255.255` |
| `"unspecified"`, `"this-network"` | `0.0.0.0` and `::`; the rest of `0.0.0.0/8` |
| `"documentation"`, `"benchmarking"` | For examples, and for measuring: `192.0.2.0/24`, `2001:db8::/32`, `198.18.0.0/15`, ... |
| `"protocol"`, `"translation"`, `"tunnel"`, `"mapped"`, `"discard"`, `"segment-routing"` | For the internet's own machinery: `192.0.0.0/24`, `64:ff9b::/96`, `2002::/16`, ... |
| `"reserved"` | Not given out: `240.0.0.0/4`, and IPv6 outside `2000::/3` |

The usual questions have a name: `is_private()`, `is_loopback()`, `is_link_local()`, `is_multicast()`, `is_unspecified()`, `is_documentation()`. `multicast_scope()` says how far a multicast address goes: `"link-local"`, `"site-local"`, `"global"`, ...

`a.special()` has the row of the registry: `network`, `kind`, `name`, `rfc`, and whether the address may be a `source`, a `destination`, is `forwardable` and `global`. `ip.special_networks()` gives all the rows, and `ip.public_addresses()` the [set](#sets) of the addresses that `is_public()` says yes to.

## Fetching what a visitor asks for

A program that fetches an address given by a visitor (a webhook, a picture, a preview of a link) can be sent to places that only it reaches: a database on `10.0.0.5`, or the cloud's keys on `169.254.169.254`. This attack has a name, SSRF. A check of the text misses `http://2130706433/` and `http://[::ffff:127.0.0.1]/`, which are `127.0.0.1` too.

`ip.host(text)` takes the host of a URL and gives the address that a browser or curl goes to:

```binx
fn may_fetch(host: String) -> Bool! {
  match ip.host(host)? {
    some(a) -> a.is_public()
    none -> false              // a name: see below
  }
}

print(may_fetch("93.184.215.14"))              // true
print(may_fetch("2130706433"))                 // false
print(may_fetch("0x7f.1"))                     // false
print(may_fetch("[::ffff:169.254.169.254]"))   // false
```

It gives `none` for a name, and fails with `Invalid` for what is neither.

- **A name can lead anywhere**: `cafe.example` may have the address `127.0.0.1`, and another one a second later. So look at the address that the connection really uses, not at the one a lookup gave before. BinX's `http` doesn't show it yet. Until it does, when you know the servers, list them in `binx.json` under [`"strict_network"`](https://github.com/binx-lang/compiler/blob/main/docs/sandbox.md#strict-network-mode): then nothing else is reached.
- **Each redirect is a new address**: turn them off (`http.without_redirecting()`) and check each one.
- **Some clouds have public addresses that only their servers reach**, as `168.63.129.16` in Azure. Add yours: `ip.public_addresses().without(ip.set(["168.63.129.16"]))`.

## Networks

```binx
let n = ip.network("192.0.2.0/24")
print(n.first().text(), " ", n.last().text())     // 192.0.2.0 192.0.2.255
print(n.mask().text())                            // 255.255.255.0
print(n.hosts().text())                           // 192.0.2.1-192.0.2.254
print(n.contains(ip.address("192.0.2.7")))        // true

for part in n.split(25) {
  print(part.text())                              // 192.0.2.0/25, then 192.0.2.128/25
}
```

`ip.network` takes only the network itself. `192.0.2.7/24` is an address in it, so it fails and says so: a list with `10.1.2.3/8` in it often has a mistake. When that is what you have:

| | |
|---|---|
| `ip.network_around("192.0.2.7/24")` | The network it's in. An address alone is a network of one |
| `ip.card("192.0.2.7/24")` | Both, as a network card has them: `.address()`, `.network()`, `.text()` |

| A network has | |
|---|---|
| `n.text()`, `n.bits()`, `n.is_v4()`, `n.is_v6()`, `n.is_single()` | `is_single` is a /32, or a /128 in IPv6 |
| `n.first()`, `n.last()`, `n.mask()`, `n.wildcard()` | `last` is the broadcast address of IPv4. `wildcard` is `0.0.0.255` for a /24 |
| `n.range()`, `n.hosts()` | All of it, and the part that computers can have. In IPv4 that is without the first and the last, except in a /31 and a /32 |
| `n.count()` | How many addresses. `none` for more than an Int holds |
| `n.contains(address)`, `n.covers(network)`, `n.overlaps(network)` | |
| `n.supernet(16)`, `n.parent()`, `n.sibling()` | The larger one of 16 bits, the one twice as large, and the other half of that |
| `n.together_with(other)` | The smallest network that covers both |
| `n.split(26)`, `n.split_into(26, most)` | Its parts, up to 65,536 or as many as you say |
| `n.parts(26)`, `n.part(26, i)` | How many there would be, and one of them, for networks too large to list |
| `n.reverse_zones()` | The zones of the DNS for its names: `2.0.192.in-addr.arpa` |
| `n.compare(other)`, `n.is_before(other)` | |

`ip.aggregate(networks)` gives the fewest networks with the same addresses.

## Ranges

```binx
let r = ip.range("192.0.2.10-192.0.2.20")
print(r.count() ?? 0)                             // 11
for i in 0..3 {
  match r.at(i) {
    some(a) -> print(a.text())                    // 192.0.2.10, then 192.0.2.11, then 192.0.2.12
    none -> break
  }
}
for n in ip.range("10.0.0.0-10.0.2.255").networks() {
  print(n.text())                                 // 10.0.0.0/23, then 10.0.2.0/24
}
```

`at(i)` goes through a range of any size without making a list. `r.addresses(most)` makes one, and fails when there would be more than `most`.

Also `text()`, `first()`, `last()`, `is_v4()`, `is_v6()`, `contains(address)`, `covers(range)`, `overlaps(range)`, `compare`, `is_before`. `networks()` gives the fewest networks that make it up, `networks_from(24)` none larger than a /24, and `network()` the only one, or `none` when it takes more.

## Sets

A set has any addresses, of both versions. Its text can have networks, ranges and addresses:

```binx
let vpn = ip.set(["10.8.0.0/16", "192.0.2.10-192.0.2.20", "2001:db8::1"])
let blocked = ip.set(["10.8.9.0/24"])
let allowed = vpn.without(blocked)

print(allowed.contains(ip.address("10.8.1.1")))   // true
print(allowed.contains(ip.address("10.8.9.1")))   // false
print(allowed.only_v6().text())                   // 2001:db8::1/128
```

| | |
|---|---|
| `ip.set(texts)`, `ip.set_of(ranges)` | A network is a range too: `n.range()`. `ip.set([])` has nothing |
| `s.contains(address)`, `s.covers(range)`, `s.overlaps(set)`, `s.is_empty()` | |
| `s.range_with(address)` | The range of the set that has the address, or `none` |
| `s.union(t)`, `s.common(t)`, `s.without(t)`, `s.complement()` | A new set. `complement` is every other address |
| `s.only_v4()`, `s.only_v6()` | |
| `s.ranges()`, `s.networks()`, `s.text()`, `s.count()` | The fewest ranges or networks, in order |
| `s.free_network(28)` | A free network to hand out, from the smallest place where it fits |

Two sets are equal (`==`) when they have the same addresses. Make a set with all its ranges at once: `union` goes through both sets each time.

## Tables

A table has a value of any type for each network. An address gets the value of the smallest network it's in:

```binx
let t = ip.table([
  ip.Entry(ip.network("10.0.0.0/8"), "office"),
  ip.Entry(ip.network("10.1.0.0/16"), "lab"),
  ip.Entry(ip.network("0.0.0.0/0"), "world")
])
print(t.get(ip.address("10.1.2.3")) ?? "")        // lab
print(t.get(ip.address("8.8.8.8")) ?? "")         // world
for e in t.all(ip.address("10.1.2.3")) {
  print(e.value)                                  // lab, then office, then world
}
```

| | |
|---|---|
| `t.get(address)`, `t.has(address)` | The value, or `none`; whether there is one |
| `t.find(address)` | The network too: `e.network`, `e.value` |
| `t.all(address)` | Every network that has it, from the smallest to the largest |
| `t.exact(network)`, `t.covering(network)`, `t.within(network)` | The value of this very network; the smallest entry that covers it; the entries in it |
| `t.with(entries)`, `t.except(networks)` | A new table with more or fewer |
| `t.entries()`, `t.len()` | |

A table for countries often comes as ranges. `for n in ip.range(line).networks()` turns each into entries.

## What counts as being in it

`contains` of a network, a range or a set, and `get` of a table, look at where the packets go:

- **An IPv4 address written as IPv6 counts as the IPv4 one**: `::ffff:10.0.0.1` is in `10.0.0.0/8`. A server that listens on both versions sees its IPv4 visitors like that, and a list of blocked networks would let them all in.
- **A zone changes nothing**: `fe80::1%eth0` is in `fe80::/10`.

In Go both answers are false, so `Unmap` and `WithZone("")` come first there. `==` and `compare` do tell them apart.

## Compared with Go, Rust and PHP

| | ip | Go: net/netip, netipx | Rust: std, ipnet, iprange | PHP |
|---|---|---|---|---|
| Strict reading, RFC 5952 | yes | yes | yes | `filter_var`, `inet_ntop` |
| Says what is wrong | yes | yes | no: "invalid IP address syntax" | no |
| Zones, IPv4 in IPv6 | yes | yes | IPv4 in IPv6. Zones in `SocketAddrV6`, as a number | no |
| The forms that browsers take (`0x7f.1`) | yes | no | in the crate url | `ip2long` takes some |
| Next, previous, `n` further | yes | next, previous | ipnet | with numbers, IPv4 |
| Reverse names, zones | yes | no | no | no |
| Networks: contains, parts, supernets | yes | contains, overlaps | ipnet | Symfony's `IpUtils::checkIp` |
| Ranges to networks and back | yes | netipx | ipnet | no |
| Sets: union, common, without, complement | yes | netipx | iprange, without complement. One version in a set | no |
| A free network from a set | yes | netipx | no | no |
| A value for each network | yes | bart, cidranger | prefix-trie, ip_network_table | no |
| Is it public | yes, from IANA's registries | no. `IsPrivate` has only `10/8` and the like | not in stable Rust (`is_global`) | `FILTER_FLAG_GLOBAL_RANGE` |
| What it's for, with name and RFC | yes | no | no | no |
| Changing a set or a table in place | no: a new one | yes | yes | |

If you come from there:

| There | Here |
|---|---|
| `netip.ParseAddr(s)`, `ParsePrefix(s)`, `ParseAddrPort(s)` | `ip.address(s)`, `ip.network_around(s)`, `ip.endpoint(s)` |
| `p.Masked()`, `p.Contains(a)`, `a.Unmap()`, `a.StringExpanded()` | A network is always masked; `n.contains(a)`, `a.unmapped()`, `a.long_text()` |
| `IPSetBuilder`, `AddPrefix`, `RemoveSet`, `Intersect`, `RemoveFreePrefix` | `ip.set_of(ranges)`, `without`, `common`, `free_network` |
| `Ipv4Net::new(a, 24)`, `hosts()`, `subnets(26)`, `Ipv4Net::aggregate(&v)` | `a.network(24)`, `hosts()`, `split(26)`, `ip.aggregate(v)` |
| `ip2long($s)`, `long2ip($n)` | `ip.address(s).number()`, `ip.from_number(n)` |
| `IpUtils::checkIp($ip, $list)` | `ip.set(list).contains(ip.address(s))` |

## Speed

On random addresses and networks, on an Apple M1 with macOS. "Tuned" is `binx build --unchecked`. Four runs of each, taking turns, the best one kept: `bench/run.sh`. Other programs were running, on 8 cores (a load of about 110), so expect a tenth more or less.

| ns for one | ip | ip (tuned) | Go | Rust |
|---|---|---|---|---|
| reading an IPv4 address | 35 | 33 | 18 | 9 |
| reading an IPv6 address | 86 | 121 | 46 | 36 |
| writing an IPv4 address | 30 | 30 | 33 | 93 |
| writing an IPv6 address | 86 | 86 | 63 | 225 |
| `is_public()` | 20 | 19 | - | - |
| making a set of 20,000 networks (a network) | 166 | 159 | 265 | 328 |
| `union` of two such sets (a network) | 32 | 28 | 200 | 326 |
| `common` (a network) | 10 | 8 | 144 | 139 |
| `without` (a network) | 22 | 21 | 61 | 196 |
| a set as networks (a network) | 13 | 11 | 40 | 50 |
| is it in a set of 20,000, IPv4 | 90 | 76 | 133 | 46 |
| is it in a set of 20,000, IPv6 | 86 | 72 | 130 | 75 |
| making a table of 200,000, IPv4 (a network) | 165 | 149 | 163 | 62 |
| making a table of 200,000, IPv6 (a network) | 209 | 192 | 170 | 96 |
| finding one among 1,000, IPv4 | 14 | 13 | 8 | 11 |
| finding one among 200,000, IPv4 | 53 | 48 | 68 | 29 |
| finding one among 200,000, IPv6 | 64 | 78 | 87 | 60 |

Go 1.25.4 has net/netip, netipx (sets) and bart 0.32.2 (tables). Rust 1.100.1 has std, iprange 0.6.7 (sets) and prefix-trie 0.10.2 (tables). All of them gave the same answers.

- **Calculating with sets** is about 3 to 15 times as fast as in Go, and 4 to 15 times as in Rust. Whether an address is in one is quicker than in Go, and up to twice as slow as in Rust.
- **Reading an address is where it's slowest**: two times Go's time, and two to four times Rust's. An address is a value of its own in memory here, and making room for it takes a third of that time.
- **Large tables** answer faster than bart, and more slowly than prefix-trie. In small ones bart is the fastest.

## How it works

- An address is two Ints, for its first and its last 64 bits.
- A set is a list of ranges in order, with at least one address between two of them. A question halves the list until it finds the place. `union` and the others go through both lists once.
- A table is a tree that takes 6 bits of an address at a time (a "poptrie", Asai and Ohara, 2015). A node says in 128 bits where its 64 ways go, so it's small. From 4,096 networks on, the first step takes 16 bits.
- What addresses are for is a table made from IANA's files by `tools/special.py`.

## Limits

- **Sets and tables don't change**: each change makes a new one, which takes about 0.3 µs for each network that it has. For a change now and then that's fine; for thousands a second it isn't.
- **A process that gets a table gets a copy**, as with every value in BinX. For a hundred networks nobody notices. A table of 200,000 is about 30 MB: keep it in one process, and let the others ask it through a channel.
- **It looks up no names**, and can't stop `http` from going to a private address behind a name: see [Fetching what a visitor asks for](#fetching-what-a-visitor-asks-for).
- **No list of countries.** Those come from others, often as ranges, and change every week. The table is for them.
- **Networks are bits, not masks with holes**: `255.0.255.0` is refused.
- **An address isn't JSON by itself**: put `a.text()` in your types, and read it with `ip.address`.
- **Zones are 64 signs of ASCII at most**, without spaces, `/`, `%` or brackets. Go takes anything there.
- **`is_public()` knows IANA's registries of December 2026.** They change about once a year.

## Tests

`./test.sh` runs the tests and requires every line of the package to run. Some of what they do:

- **Go**: 4,000 random texts of addresses, 2,000 of networks and endpoints, 400 pairs of sets and 40 tables, with the answers of net/netip, netipx and bart. `tools/compare/go` makes more.
- **Python**: 1,000 networks with their masks, parts, hosts and reverse names, and 200 lists to aggregate.
- **Node**: 3,000 hosts written in every odd way.
- **IANA**: each row of both registries, and the addresses beside each of its networks.
- **Random texts**, 20,000 in each run, to see that nothing stops the program and that what is read comes back the same.

## License

[Apache License, Version 2.0](LICENSE). [NOTICE](NOTICE) names what was made from the work of others.
