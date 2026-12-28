// The work of bench/speed.bx with std::net, ipnet, iprange and prefix-trie.
use ipnet::{Ipv4Net, Ipv6Net};
use iprange::IpRange;
use prefix_trie::PrefixMap;
use std::hint::black_box;
use std::net::{IpAddr, Ipv4Addr, Ipv6Addr};
use std::time::Instant;

const V4: [&str; 4] = ["192.168.100.1", "10.0.0.1", "203.0.113.77", "8.8.8.8"];
const V6: [&str; 4] = [
    "2001:db8::1",
    "2606:4700:4700::1111",
    "fe80::1ff:fe23:4567:890a",
    "2001:0db8:0000:0000:0000:ff00:0042:8329",
];
const CALLS: usize = 1_000_000;

fn show(name: &str, per: usize, turns: usize, mut work: impl FnMut() -> usize) {
    let mut best = u128::MAX;
    let mut sum = 0;
    for _ in 0..turns {
        let start = Instant::now();
        sum = black_box(work());
        best = best.min(start.elapsed().as_nanos());
    }
    println!("{name}\t{:.1}\t{sum}", best as f64 / per as f64);
}

fn after(n: u64) -> u64 {
    n.wrapping_mul(6364136223846793005).wrapping_add(1442695040888963407)
}
fn upto(n: u64, most: u64) -> u64 {
    (n >> 33) % most
}
fn number(n: u64) -> Ipv4Addr {
    Ipv4Addr::from((upto(n, 0x7FFFFFFF) * 2) as u32)
}
fn v4_networks(count: usize, mut n: u64) -> Vec<Ipv4Net> {
    (0..count)
        .map(|_| {
            n = after(n);
            let a = number(n);
            n = after(n);
            Ipv4Net::new(a, 16 + upto(n, 9) as u8).unwrap().trunc()
        })
        .collect()
}
fn v6_address(mut n: u64) -> Ipv6Addr {
    let mut g = [0x2A00u16; 8];
    for x in g.iter_mut().skip(1) {
        n = after(n);
        *x = upto(n, 65536) as u16;
    }
    Ipv6Addr::from(g)
}
fn v6_networks(count: usize, mut n: u64) -> Vec<Ipv6Net> {
    (0..count)
        .map(|_| {
            n = after(n);
            Ipv6Net::new(v6_address(n), 29 + upto(n, 20) as u8).unwrap().trunc()
        })
        .collect()
}
fn addresses<A>(count: usize, mut n: u64, of: impl Fn(u64) -> A) -> Vec<A> {
    (0..count)
        .map(|_| {
            n = after(n);
            of(n)
        })
        .collect()
}
fn parse(texts: &[&str; 4]) -> usize {
    let mut sum = 0;
    for i in 0..CALLS {
        if let Ok(a) = black_box(texts[i & 3]).parse::<IpAddr>() {
            sum += if a.is_ipv4() { 1 } else { 2 };
        }
    }
    sum
}

fn main() {
    let some4 = addresses(200_000, 5, number);
    let some6 = addresses(200_000, 6, v6_address);
    show("parse v4", CALLS, 7, || parse(&V4));
    show("parse v6", CALLS, 7, || parse(&V6));
    show("text v4", 200_000, 20, || some4.iter().map(|a| a.to_string().len()).sum());
    show("text v6", 200_000, 20, || some6.iter().map(|a| a.to_string().len()).sum());

    let a4 = v4_networks(20_000, 2);
    let b4 = v4_networks(20_000, 3);
    let n6 = v6_networks(20_000, 4);
    // iprange keeps networks, not ranges: its numbers of them aren't the same.
    let set4 = |n: &[Ipv4Net]| n.iter().copied().collect::<IpRange<Ipv4Net>>();
    let set6 = |n: &[Ipv6Net]| n.iter().copied().collect::<IpRange<Ipv6Net>>();
    show("set of 20,000 v4", 20_000, 10, || set4(&a4).iter().count());
    show("set of 20,000 v6", 20_000, 10, || set6(&n6).iter().count());
    let (a, b, six) = (set4(&a4), set4(&b4), set6(&n6));
    show("union", 40_000, 20, || a.merge(&b).iter().count());
    show("common", 40_000, 20, || a.intersect(&b).iter().count());
    show("without", 40_000, 20, || a.exclude(&b).iter().count());
    show("set to networks", 20_000, 20, || a.iter().count());
    show("in a set of 20,000 v4", 200_000, 10, || some4.iter().filter(|x| a.contains(*x)).count());
    show("in a set of 20,000 v6", 200_000, 10, || some6.iter().filter(|x| six.contains(*x)).count());

    let few: PrefixMap<Ipv4Net, usize> = v4_networks(1_000, 1).into_iter().enumerate().map(|(i, n)| (n, i)).collect();
    let many4 = v4_networks(200_000, 7);
    let many6 = v6_networks(200_000, 8);
    let table4 = || many4.iter().enumerate().map(|(i, n)| (*n, i)).collect::<PrefixMap<_, _>>();
    let table6 = || many6.iter().enumerate().map(|(i, n)| (*n, i)).collect::<PrefixMap<_, _>>();
    show("table of 200,000 v4", 200_000, 5, || table4().len());
    show("table of 200,000 v6", 200_000, 5, || table6().len());
    let (t4, t6) = (table4(), table6());
    let one4 = |t: &PrefixMap<Ipv4Net, usize>, a: &Ipv4Addr| t.get_lpm(&Ipv4Net::from(*a)).map_or(0, |x| *x.1);
    show("look up in 1,000 v4", 200_000, 10, || some4.iter().map(|a| one4(&few, a)).sum());
    show("look up in 200,000 v4", 200_000, 10, || some4.iter().map(|a| one4(&t4, a)).sum());
    show("look up in 200,000 v6", 200_000, 10, || {
        some6.iter().map(|a| t6.get_lpm(&Ipv6Net::from(*a)).map_or(0, |x| *x.1)).sum()
    });
}
