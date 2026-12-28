// What Go's net/netip, go4.org/netipx and gaissmai/bart say about random
// addresses, networks and sets, for tests/go_test.bx:
//
//	go run . 20000 1 > ../../../tests/data/go.txt
//
// The first number is how many texts, the second the seed.
package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"net/netip"
	"os"
	"strconv"
	"strings"

	"github.com/gaissmai/bart"
	"go4.org/netipx"
)

var r *rand.Rand
var out = bufio.NewWriter(os.Stdout)

func line(cells ...string) { fmt.Fprintln(out, strings.Join(cells, "\t")) }

func bytes(n int) []byte {
	b := make([]byte, n)
	r.Read(b)
	// Many zeros and ones, as real addresses have.
	for i := range b {
		switch r.Intn(4) {
		case 0:
			b[i] = 0
		case 1:
			if r.Intn(3) == 0 {
				b[i] = 255
			}
		}
	}
	return b
}

func addr() netip.Addr {
	n := 4
	if r.Intn(2) == 0 {
		n = 16
	}
	a, _ := netip.AddrFromSlice(bytes(n))
	return a
}

// Close to one another, so that networks meet.
func near(v6 bool) netip.Addr {
	if v6 {
		b := []byte{0x20, 1, 0xd, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
		b[4+r.Intn(12)] = byte(r.Intn(4)) << r.Intn(7)
		b[15] = byte(r.Intn(8))
		a, _ := netip.AddrFromSlice(b)
		return a
	}
	a, _ := netip.AddrFromSlice([]byte{10, byte(r.Intn(3)), byte(r.Intn(4)) << r.Intn(7), byte(r.Intn(256))})
	return a
}

func prefix() netip.Prefix {
	a := near(r.Intn(2) == 0)
	least := 14
	if a.Is6() {
		least = 32
	}
	p, _ := a.Prefix(least + r.Intn(a.BitLen()-least+1))
	return p
}

// A text of an address, with something wrong with it now and then.
func text() string {
	a := addr()
	s := a.String()
	switch r.Intn(4) {
	case 0:
		s = a.StringExpanded()
	case 1:
		if a.Is6() {
			b := a.As16()
			v4, _ := netip.AddrFromSlice(b[12:])
			long := netip.AddrFrom16(b).StringExpanded()
			s = long[:30] + v4.String()
		}
	}
	signs := "0123456789abcdefABCDEF:::...%/ gx"
	for r.Intn(3) == 0 {
		at := r.Intn(len(s) + 1)
		switch r.Intn(3) {
		case 0:
			s = s[:at] + string(signs[r.Intn(len(signs))]) + s[at:]
		case 1:
			if at < len(s) {
				s = s[:at] + s[at+1:]
			}
		case 2:
			if at < len(s) {
				s = s[:at] + string(signs[r.Intn(len(signs))]) + s[at+1:]
			}
		}
		if s == "" {
			break
		}
	}
	return s
}

func set() (*netipx.IPSet, string) {
	var b netipx.IPSetBuilder
	var all []string
	for i := r.Intn(7); i >= 0; i-- {
		if r.Intn(2) == 0 {
			p := prefix()
			b.AddPrefix(p)
			all = append(all, p.String())
			continue
		}
		v6 := r.Intn(2) == 0
		from, to := near(v6), near(v6)
		if to.Less(from) {
			from, to = to, from
		}
		x := netipx.IPRangeFrom(from, to)
		b.AddRange(x)
		all = append(all, x.String())
	}
	s, _ := b.IPSet()
	return s, strings.Join(all, ",")
}

func ranges(s *netipx.IPSet) string {
	var all []string
	for _, x := range s.Ranges() {
		all = append(all, x.String())
	}
	return strings.Join(all, ",")
}

func prefixes(list []netip.Prefix) string {
	var all []string
	for _, x := range list {
		all = append(all, x.String())
	}
	return strings.Join(all, ",")
}

func main() {
	n, _ := strconv.Atoi(os.Args[1])
	seed, _ := strconv.Atoi(os.Args[2])
	r = rand.New(rand.NewSource(int64(seed)))
	defer out.Flush()

	for i := 0; i < n; i++ {
		s := text()
		a, err := netip.ParseAddr(s)
		if err != nil {
			line("address", s, "-", "", "", "")
			continue
		}
		line("address", s, a.String(), a.StringExpanded(), a.Next().String(), a.Prev().String())
	}

	for i := 0; i < n/4; i++ {
		s := text()
		s = s + "/" + []string{"0", "8", "24", "31", "32", "33", "64", "127", "128", "129", "07", "", "+1", "1x"}[r.Intn(14)]
		p, err := netip.ParsePrefix(s)
		if err != nil {
			line("network", s, "-", "", "")
			continue
		}
		line("network", s, p.Masked().String(), netipx.PrefixLastIP(p).String(), strconv.FormatBool(p.Masked() == p))
	}

	for i := 0; i < n/4; i++ {
		a := addr()
		s := netip.AddrPortFrom(a, uint16(r.Intn(65536))).String()
		if r.Intn(4) == 0 {
			at := r.Intn(len(s))
			s = s[:at] + s[at+1:]
		}
		p, err := netip.ParseAddrPort(s)
		if err != nil {
			line("endpoint", s, "-", "")
			continue
		}
		line("endpoint", s, p.Addr().String(), strconv.Itoa(int(p.Port())))
	}

	for i := 0; i < n/10; i++ {
		a, at := set()
		b, bt := set()
		var both, rest, all netipx.IPSetBuilder
		both.AddSet(a)
		both.Intersect(b)
		rest.AddSet(a)
		rest.RemoveSet(b)
		all.AddSet(a)
		all.AddSet(b)
		x, _ := both.IPSet()
		y, _ := rest.IPSet()
		z, _ := all.IPSet()
		all.Complement()
		c, _ := all.IPSet()
		line("set", at, bt, ranges(a), prefixes(a.Prefixes()), ranges(x), ranges(y), ranges(z), ranges(c), strconv.FormatBool(a.Overlaps(b)))

		p := prefix()
		line("in", at, p.String(), strconv.FormatBool(a.ContainsPrefix(p)), strconv.FormatBool(a.OverlapsPrefix(p)), strconv.FormatBool(a.Contains(p.Addr())))
		bits := 20 + r.Intn(13)
		free, _, ok := a.RemoveFreePrefix(uint8(bits))
		if ok {
			line("free", at, strconv.Itoa(bits), free.String())
		} else {
			line("free", at, strconv.Itoa(bits), "-")
		}
	}

	for i := 0; i < n/100; i++ {
		var t bart.Table[int]
		var all []string
		for k := 0; k < 1+r.Intn(60); k++ {
			p := prefix()
			if r.Intn(50) == 0 {
				p, _ = p.Addr().Prefix(0)
			}
			t.Insert(p, k)
			all = append(all, p.String())
		}
		var asked []string
		for k := 0; k < 20; k++ {
			a := near(r.Intn(2) == 0)
			answer := "-"
			if v, ok := t.Lookup(a); ok {
				answer = strconv.Itoa(v)
			}
			asked = append(asked, a.String()+"="+answer)
		}
		p := prefix()
		covering := "-"
		if c, _, ok := t.LookupPrefixLPM(p); ok {
			covering = c.String()
		}
		var in []string
		for c := range t.Subnets(p) {
			in = append(in, c.String())
		}
		line("table", strings.Join(all, ","), strings.Join(asked, ","), p.String(), covering, strings.Join(in, ","))
	}
}
