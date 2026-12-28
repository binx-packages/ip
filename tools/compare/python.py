"""
What Python's ipaddress says about random networks, for tests/python_test.bx:

    python3 tools/compare/python.py 1500 1 > tests/data/python.txt
"""
import ipaddress
import random
import sys

random.seed(int(sys.argv[2]))


def address():
    size = random.choice([32, 128])
    n = random.getrandbits(size)
    for _ in range(3):
        n &= random.choice([(1 << size) - 1, random.getrandbits(size), ~(((1 << 16) - 1) << 16 * random.randrange(size // 16))])
    return (ipaddress.IPv4Address if size == 32 else ipaddress.IPv6Address)(n)


for _ in range(int(sys.argv[1])):
    a = address()
    size = a.max_prefixlen
    bits = random.randint(0, size)
    n = ipaddress.ip_network(f"{a}/{bits}", strict=False)
    up = random.randint(0, bits)
    down = min(size, bits + random.randint(0, 5))
    parts = list(n.subnets(new_prefix=down))
    # Python leaves out the first address of an IPv6 network; this package, as
    # Rust's ipnet, does not.
    v4 = size == 32 and bits < 31
    print("network", a, bits, n, n.netmask, n.hostmask, n.broadcast_address, n.supernet(new_prefix=up), up, down,
          ",".join(map(str, parts)), a.reverse_pointer, n[1] if v4 else n[0], n[-2] if v4 else n[-1], sep="\t")

for _ in range(int(sys.argv[1]) // 5):
    some = []
    base = address()
    for _ in range(random.randint(1, 12)):
        near = int(base) ^ random.getrandbits(5) << random.choice([0, 3, 6])
        some.append(ipaddress.ip_network(f"{type(base)(near)}/{base.max_prefixlen - random.randint(0, 9)}", strict=False))
    print("aggregate", ",".join(map(str, some)), ",".join(map(str, ipaddress.collapse_addresses(some))), sep="\t")
