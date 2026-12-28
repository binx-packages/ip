// The work of bench/speed.bx with net/netip, go4.org/netipx and gaissmai/bart.
package main

import (
	"fmt"
	"net/netip"
	"time"

	"github.com/gaissmai/bart"
	"go4.org/netipx"
)

var v4 = []string{"192.168.100.1", "10.0.0.1", "203.0.113.77", "8.8.8.8"}
var v6 = []string{"2001:db8::1", "2606:4700:4700::1111", "fe80::1ff:fe23:4567:890a", "2001:0db8:0000:0000:0000:ff00:0042:8329"}

const calls = 1_000_000

func show(name string, per, turns int, work func() int) {
	best := time.Duration(1 << 62)
	sum := 0
	for i := 0; i < turns; i++ {
		start := time.Now()
		sum = work()
		if took := time.Since(start); took < best {
			best = took
		}
	}
	fmt.Printf("%s\t%.1f\t%d\n", name, float64(best.Nanoseconds())/float64(per), sum)
}

func after(n uint64) uint64       { return n*6364136223846793005 + 1442695040888963407 }
func upto(n uint64, most int) int { return int(n>>33) % most }
func number(n uint64) netip.Addr {
	x := uint32(upto(n, 0x7FFFFFFF) * 2)
	return netip.AddrFrom4([4]byte{byte(x >> 24), byte(x >> 16), byte(x >> 8), byte(x)})
}

func v4Networks(count int, n uint64) (out []netip.Prefix) {
	for i := 0; i < count; i++ {
		n = after(n)
		a := number(n)
		n = after(n)
		p, _ := a.Prefix(16 + upto(n, 9))
		out = append(out, p)
	}
	return
}

func v6Address(n uint64) netip.Addr {
	b := [16]byte{0x2A, 0}
	for i := 2; i < 16; i += 2 {
		n = after(n)
		two := upto(n, 65536)
		b[i], b[i+1] = byte(two>>8), byte(two)
	}
	return netip.AddrFrom16(b)
}

func v6Networks(count int, n uint64) (out []netip.Prefix) {
	for i := 0; i < count; i++ {
		n = after(n)
		p, _ := v6Address(n).Prefix(29 + upto(n, 20))
		out = append(out, p)
	}
	return
}

func addresses(count int, n uint64, of func(uint64) netip.Addr) (out []netip.Addr) {
	for i := 0; i < count; i++ {
		n = after(n)
		out = append(out, of(n))
	}
	return
}

func setOf(networks []netip.Prefix) *netipx.IPSet {
	var b netipx.IPSetBuilder
	for _, n := range networks {
		b.AddPrefix(n)
	}
	s, _ := b.IPSet()
	return s
}

func tableOf(networks []netip.Prefix) *bart.Table[int] {
	t := new(bart.Table[int])
	for i, n := range networks {
		t.Insert(n, i)
	}
	return t
}

func parse(texts []string) (sum int) {
	for i := 0; i < calls; i++ {
		a, err := netip.ParseAddr(texts[i&3])
		if err == nil {
			if a.Is4() {
				sum++
			} else {
				sum += 2
			}
		}
	}
	return
}

func write(all []netip.Addr) (sum int) {
	for _, a := range all {
		sum += len(a.String())
	}
	return
}

func in(s *netipx.IPSet, all []netip.Addr) (sum int) {
	for _, a := range all {
		if s.Contains(a) {
			sum++
		}
	}
	return
}

func lookUp(t *bart.Table[int], all []netip.Addr) (sum int) {
	for _, a := range all {
		v, _ := t.Lookup(a)
		sum += v
	}
	return
}

func main() {
	some4 := addresses(200_000, 5, number)
	some6 := addresses(200_000, 6, v6Address)
	show("parse v4", calls, 7, func() int { return parse(v4) })
	show("parse v6", calls, 7, func() int { return parse(v6) })
	show("text v4", 200_000, 20, func() int { return write(some4) })
	show("text v6", 200_000, 20, func() int { return write(some6) })

	a4 := v4Networks(20_000, 2)
	b4 := v4Networks(20_000, 3)
	n6 := v6Networks(20_000, 4)
	show("set of 20,000 v4", 20_000, 10, func() int { return len(setOf(a4).Ranges()) })
	show("set of 20,000 v6", 20_000, 10, func() int { return len(setOf(n6).Ranges()) })
	a, b, six := setOf(a4), setOf(b4), setOf(n6)
	with := func(change func(*netipx.IPSetBuilder)) func() int {
		return func() int {
			var x netipx.IPSetBuilder
			x.AddSet(a)
			change(&x)
			s, _ := x.IPSet()
			return len(s.Ranges())
		}
	}
	show("union", 40_000, 20, with(func(x *netipx.IPSetBuilder) { x.AddSet(b) }))
	show("common", 40_000, 20, with(func(x *netipx.IPSetBuilder) { x.Intersect(b) }))
	show("without", 40_000, 20, with(func(x *netipx.IPSetBuilder) { x.RemoveSet(b) }))
	show("set to networks", 20_000, 20, func() int { return len(a.Prefixes()) })
	show("in a set of 20,000 v4", 200_000, 10, func() int { return in(a, some4) })
	show("in a set of 20,000 v6", 200_000, 10, func() int { return in(six, some6) })

	few := tableOf(v4Networks(1_000, 1))
	many4, many6 := v4Networks(200_000, 7), v6Networks(200_000, 8)
	show("table of 200,000 v4", 200_000, 5, func() int { return tableOf(many4).Size() })
	show("table of 200,000 v6", 200_000, 5, func() int { return tableOf(many6).Size() })
	t4, t6 := tableOf(many4), tableOf(many6)
	show("look up in 1,000 v4", 200_000, 10, func() int { return lookUp(few, some4) })
	show("look up in 200,000 v4", 200_000, 10, func() int { return lookUp(t4, some4) })
	show("look up in 200,000 v6", 200_000, 10, func() int { return lookUp(t6, some6) })
}
