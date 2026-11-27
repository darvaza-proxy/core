package core_test

// cspell:words alef ｇｏｏｄ

import (
	"net"
	"net/netip"
	"strings"
	"testing"

	"darvaza.org/core"
)

// Compile-time verification that test case types implement TestCase interface
var (
	_ core.TestCase = splitAddrPortTestCase{}
	_ core.TestCase = splitHostPortTestCase{}
	_ core.TestCase = splitHostPortASCIITestCase{}
	_ core.TestCase = splitAddrPortASCIITestCase{}
	_ core.TestCase = makeHostPortTestCase{}
	_ core.TestCase = joinHostPortTestCase{}
)

type splitAddrPortTestCase struct {
	addr     netip.Addr
	name     string
	addrPort string
	port     uint16
	rejected bool
}

func (tc splitAddrPortTestCase) Name() string {
	return tc.name
}

func (tc splitAddrPortTestCase) Test(t *testing.T) {
	addr, port, err := core.SplitAddrPort(tc.addrPort)

	core.AssertEqual(t, tc.addr, addr, "address")
	core.AssertEqual(t, tc.port, port, "port")

	if tc.rejected {
		// A rejection names the whole input.
		rejection := core.AssertMustErrorAs[*net.AddrError](t, err, "error")
		core.AssertEqual(t, tc.addrPort, rejection.Addr, "error address")
		return
	}

	core.AssertNoError(t, err, "error")
}

// newSplitAddrPortTestCase declares an accepted input by the address
// and port it splits into; MustParseAddr refuses an empty address.
func newSplitAddrPortTestCase(name, addrPort, addr string, port uint16) splitAddrPortTestCase {
	return splitAddrPortTestCase{
		addr:     netip.MustParseAddr(addr),
		name:     name,
		addrPort: addrPort,
		port:     port,
	}
}

// newSplitAddrPortTestCasePortOnly declares an accepted input carrying a
// port alone, which splits into the zero netip.Addr and that port.
func newSplitAddrPortTestCasePortOnly(name, addrPort string, port uint16) splitAddrPortTestCase {
	return splitAddrPortTestCase{
		addr:     netip.Addr{},
		name:     name,
		addrPort: addrPort,
		port:     port,
	}
}

// newSplitAddrPortTestCaseRejected declares an input SplitAddrPort
// rejects, returning its zero values.
func newSplitAddrPortTestCaseRejected(name, addrPort string) splitAddrPortTestCase {
	return splitAddrPortTestCase{
		name:     name,
		addrPort: addrPort,
		rejected: true,
	}
}

func splitAddrPortTestCases() []splitAddrPortTestCase {
	return core.S(
		// An IP address splits from its port, which is 0 where the
		// input carries none.
		newSplitAddrPortTestCase("unspecified IPv4", "0.0.0.0:6060", "0.0.0.0", 6060),
		newSplitAddrPortTestCase("IPv6 no port", "::1", "::1", 0),
		newSplitAddrPortTestCase("bracketed IPv6 no port", "[::1]", "::1", 0),
		newSplitAddrPortTestCase("bracketed IPv6 and port", "[::1]:1234", "::1", 1234),
		newSplitAddrPortTestCase("bracketed IPv6 and port 0", "[::1]:0", "::1", 0),
		newSplitAddrPortTestCase("IPv6 zone", "[fe80::1%eth0]:80", "fe80::1%eth0", 80),
		newSplitAddrPortTestCase("unspecified IPv6", "[::]:6060", "::", 6060),
		// A port alone splits with no address.
		newSplitAddrPortTestCasePortOnly("port only", ":6060", 6060),

		// A host UTS 46 maps into an IP address comes back as that
		// address.
		newSplitAddrPortTestCase("ideographic full stops IPv4", "１２７。０。０。１:80", "127.0.0.1", 80),
		newSplitAddrPortTestCase("full-width IPv6", "：：１", "::1", 0),

		// A rune UTS 46 maps into ':' separates a port after the ']' as
		// ':' does.
		newSplitAddrPortTestCase("full-width colon port", "[::1]：80", "::1", 80),

		// A zone comes back as written, case included, where the address
		// before it goes through UTS 46, and '％' and '﹪' separate it as
		// '%' does.
		newSplitAddrPortTestCase("full-width IPv6 zone", "[fe80::１%ETH0]:80", "fe80::1%ETH0", 80),
		newSplitAddrPortTestCase("full-width percent zone", "[fe80::1％ETH0]:80", "fe80::1%ETH0", 80),
		newSplitAddrPortTestCase("small percent zone", "[fe80::1﹪ETH0]:80", "fe80::1%ETH0", 80),
		newSplitAddrPortTestCase("IPv6 zone without brackets", "fe80::１%ETH0", "fe80::1%ETH0", 0),
		newSplitAddrPortTestCase("IPv4-mapped IPv6 zone", "[::ffff:192.0.2.1%eth0]:80", "::ffff:192.0.2.1%eth0", 80),
		// A zone may be an interface's index, or hold a '.', as the name
		// of a Linux VLAN interface does.
		newSplitAddrPortTestCase("numeric zone", "[fe80::1%14]:80", "fe80::1%14", 80),
		newSplitAddrPortTestCase("dotted zone without brackets", "fe80::1%eth0.100", "fe80::1%eth0.100", 0),

		// A zone after anything but an IPv6 address is rejected.
		newSplitAddrPortTestCaseRejected("zone after IPv4", "192.0.2.1%eth0:80"),
		newSplitAddrPortTestCaseRejected("zone after a name", "name%eth0:80"),
		// A zone holds no bracket, colon, zone separator or NUL.
		newSplitAddrPortTestCaseRejected("zone with a ']'", "fe80::1%a]"),
		newSplitAddrPortTestCaseRejected("zone with a '['", "[fe80::1%a[b]:80"),
		newSplitAddrPortTestCaseRejected("zone with a ':'", "[fe80::1%a:b]:80"),
		newSplitAddrPortTestCaseRejected("zone with a ':' without brackets", "fe80::1%a:b"),
		newSplitAddrPortTestCaseRejected("zone with a zone separator", "[fe80::1%a%b]:80"),
		newSplitAddrPortTestCaseRejected("zone with a NUL", "[fe80::1%a\x00b]:80"),

		// A port that is not a number is rejected.
		newSplitAddrPortTestCaseRejected("bracketed IPv6 word port", "[::1]:port"),
		newSplitAddrPortTestCaseRejected("bracketed IPv6 empty port", "[::1]:"),

		// A host that is not an IP address is rejected, a valid name
		// included.
		newSplitAddrPortTestCaseRejected("name and port", "name:1234"),
		newSplitAddrPortTestCaseRejected("invalid punycode", "xn--a:80"),

		// The split rejects an empty input.
		newSplitAddrPortTestCaseRejected("empty", ""),
	)
}

func TestSplitAddrPort(t *testing.T) {
	core.RunTestCases(t, splitAddrPortTestCases())
}

func BenchmarkSplitAddrPort(b *testing.B) {
	b.Run("IPv6 zone", benchSplitAddrPort("[fe80::1%eth0]:80"))
	b.Run("full-width IPv6 zone", benchSplitAddrPort("[fe80::１%eth0]:80"))
}

// benchSplitAddrPort splits the input through SplitAddrPort, once before
// the timed loop to stop the benchmark where the split fails.
func benchSplitAddrPort(hostPort string) func(*testing.B) {
	return func(b *testing.B) {
		if _, _, err := core.SplitAddrPort(hostPort); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _, _ = core.SplitAddrPort(hostPort)
		}
	}
}

type splitHostPortTestCase struct {
	name     string
	hostPort string
	host     string
	port     string
	rejected bool
}

func (tc splitHostPortTestCase) Name() string {
	return tc.name
}

func (tc splitHostPortTestCase) Test(t *testing.T) {
	host, port, err := core.SplitHostPort(tc.hostPort)

	core.AssertEqual(t, tc.host, host, "host")
	core.AssertEqual(t, tc.port, port, "port")

	if tc.rejected {
		// A rejection names the whole input.
		rejection := core.AssertMustErrorAs[*net.AddrError](t, err, "error")
		core.AssertEqual(t, tc.hostPort, rejection.Addr, "error address")
		return
	}

	core.AssertMustNoError(t, err, "error")

	// JoinHostPort joins the host and port again, into a string that
	// splits back into the same pair.
	joined, err := core.JoinHostPort(host, port)
	core.AssertMustNoError(t, err, "join error")
	againHost, againPort, err := core.SplitHostPort(joined)
	core.AssertMustNoError(t, err, "resplit error")
	core.AssertEqual(t, host, againHost, "resplit host")
	core.AssertEqual(t, port, againPort, "resplit port")
}

// newSplitHostPortTestCase declares an accepted input by the host and
// port it splits into; the port is empty where the input carries none.
func newSplitHostPortTestCase(name, hostPort, host, port string) splitHostPortTestCase {
	return splitHostPortTestCase{
		name:     name,
		hostPort: hostPort,
		host:     core.MustNotZeroForTest(host),
		port:     port,
	}
}

// newSplitHostPortTestCasePortOnly declares an accepted input carrying
// a port alone, which splits into an empty host and that port.
func newSplitHostPortTestCasePortOnly(name, hostPort, port string) splitHostPortTestCase {
	return splitHostPortTestCase{
		name:     name,
		hostPort: hostPort,
		host:     "",
		port:     core.MustNotZeroForTest(port),
	}
}

// newSplitHostPortTestCaseRejected declares an input SplitHostPort
// rejects, returning empty strings.
func newSplitHostPortTestCaseRejected(name, hostPort string) splitHostPortTestCase {
	return splitHostPortTestCase{
		name:     name,
		hostPort: hostPort,
		rejected: true,
	}
}

func splitHostPortTestCases() []splitHostPortTestCase {
	label63 := strings.Repeat("a", 63)
	label64 := label63 + "a"
	name253 := strings.Join(core.S(label63, label63, label63, label63[2:]), ".")
	name254 := name253 + "a"
	label66UTF8 := strings.Repeat("世", 22)

	return core.S(
		// A name splits from its port, which comes back in canonical
		// form.
		newSplitHostPortTestCase("name", "name", "name", ""),
		newSplitHostPortTestCase("dotted name", "good.name", "good.name", ""),
		newSplitHostPortTestCase("name and port", "name:1234", "name", "1234"),
		newSplitHostPortTestCase("name and port 0", "name:0", "name", "0"),
		newSplitHostPortTestCase("name and port 65535", "name:65535", "name", "65535"),
		newSplitHostPortTestCase("name and padded port", "name:0080", "name", "80"),
		newSplitHostPortTestCase("name and padded port 0", "name:00", "name", "0"),

		// A name comes back as UTS 46 maps it, in Unicode.
		newSplitHostPortTestCase("international name", "Hello.世界", "hello.世界", ""),
		newSplitHostPortTestCase("full-width name", "ｇｏｏｄ.name", "good.name", ""),
		newSplitHostPortTestCase("ideographic full stop", "good。name", "good.name", ""),
		newSplitHostPortTestCase("punycode name", "hello.xn--rhqv96g", "hello.世界", ""),
		newSplitHostPortTestCase("punycode middle dot", "xn--ll-0ea", "l·l", ""),
		newSplitHostPortTestCase("ignored rune", "a\u200Bb.name", "ab.name", ""),
		newSplitHostPortTestCase("symbol", "☃.name", "☃.name", ""),

		// A label holds letters, digits, '_' and '-', and only the last
		// label of a name is judged as a number.
		newSplitHostPortTestCase("underscore label", "a_b.name", "a_b.name", ""),
		newSplitHostPortTestCase("double hyphen label", "ab--c.name", "ab--c.name", ""),
		newSplitHostPortTestCase("xn-- inside a label", "axn--b.name", "axn--b.name", ""),
		// A hyphen at an end of a label's ASCII characters is not at an
		// end of the label when a character outside ASCII lies beyond it.
		newSplitHostPortTestCase("hyphen after international character", "世-a.name", "世-a.name", ""),
		newSplitHostPortTestCase("hyphen before international character", "a-世.name", "a-世.name", ""),
		newSplitHostPortTestCase("numeric label", "123.name", "123.name", ""),
		newSplitHostPortTestCase("non-hexadecimal 0x label", "name.0xg", "name.0xg", ""),

		// A label holds up to 63 octets, and a name up to 253, counted
		// in the ASCII form.
		newSplitHostPortTestCase("63-octet label", label63, label63, ""),
		newSplitHostPortTestCase("253-octet name", name253, name253, ""),
		newSplitHostPortTestCase("66-octet UTF-8 label", label66UTF8, label66UTF8, ""),

		// A name UTS 46 maps into an IP address comes back as that
		// address.
		newSplitHostPortTestCase("full-width zero", "０", "0.0.0.0", ""),
		newSplitHostPortTestCase("ideographic full stops IPv4", "１２７。０。０。１", "127.0.0.1", ""),
		newSplitHostPortTestCase("full-width IPv6", "：：１", "::1", ""),

		// An IP address splits from its port and comes back in
		// canonical text.
		newSplitHostPortTestCase("unspecified IPv4", "0.0.0.0:6060", "0.0.0.0", "6060"),
		// "0" is read as an IP address before it can be taken as a name.
		newSplitHostPortTestCase("unspecified IPv4 short", "0:6060", "0.0.0.0", "6060"),
		newSplitHostPortTestCase("IPv6 no port", "::1", "::1", ""),
		// An IPv6 address without brackets is read whole, its last group
		// included, so a port needs the brackets.
		newSplitHostPortTestCase("IPv6 trailing group", "::1:8080", "::1:8080", ""),
		// The runes UTS 46 maps into ':' count as ':' do, so these too
		// are read whole.
		newSplitHostPortTestCase("full-width IPv6 trailing group", "：：１:8080", "::1:8080", ""),
		newSplitHostPortTestCase("small colon IPv6", "fe80:﹕1", "fe80::1", ""),
		newSplitHostPortTestCase("vertical colon IPv6", "fe80︓:1", "fe80::1", ""),
		// One separates a port where ':' does: as the only colon, or
		// after the ']'.
		newSplitHostPortTestCase("full-width colon port", "example.com：80", "example.com", "80"),
		newSplitHostPortTestCase("bracketed small colon port", "[::1]﹕80", "::1", "80"),
		newSplitHostPortTestCase("bracketed IPv6 no port", "[::1]", "::1", ""),
		newSplitHostPortTestCase("bracketed IPv6 and port", "[::1]:1234", "::1", "1234"),
		newSplitHostPortTestCase("non-canonical IPv6", "[2001:DB8:0::1]:80", "2001:db8::1", "80"),
		newSplitHostPortTestCase("IPv6 zone", "[fe80::1%eth0]:80", "fe80::1%eth0", "80"),
		newSplitHostPortTestCase("unspecified IPv6", "[::]:6060", "::", "6060"),

		// A zone comes back as written, case included, where the address
		// before it goes through UTS 46, and '％' and '﹪' separate it as
		// '%' does.
		newSplitHostPortTestCase("IPv6 zone in capitals", "[fe80::1%ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitHostPortTestCase("full-width IPv6 zone", "[fe80::１%ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitHostPortTestCase("full-width percent zone", "[fe80::1％ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitHostPortTestCase("small percent zone", "[fe80::1﹪ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitHostPortTestCase("IPv6 zone without brackets", "fe80::１%ETH0", "fe80::1%ETH0", ""),
		newSplitHostPortTestCase("bracketed IPv6 zone no port", "[fe80::1%ETH0]", "fe80::1%ETH0", ""),
		newSplitHostPortTestCase("IPv4-mapped IPv6 zone", "[::ffff:192.0.2.1%eth0]:80", "::ffff:192.0.2.1%eth0", "80"),
		// A zone may be an interface's index, or hold a '.', as the name
		// of a Linux VLAN interface does.
		newSplitHostPortTestCase("numeric zone", "[fe80::1%14]:80", "fe80::1%14", "80"),
		newSplitHostPortTestCase("dotted zone without brackets", "fe80::1%eth0.100", "fe80::1%eth0.100", ""),

		// A port alone splits with an empty host.
		newSplitHostPortTestCasePortOnly("port only", ":6060", "6060"),
		newSplitHostPortTestCasePortOnly("port only padded", ":0080", "80"),

		// Brackets come off any host, a name or an IPv4 address as well
		// as an IPv6 one.
		newSplitHostPortTestCase("bracketed name", "[name]:80", "name", "80"),
		newSplitHostPortTestCase("bracketed IPv4", "[192.0.2.1]:80", "192.0.2.1", "80"),

		// A ':' carries a port, a decimal number from 0 to 65535.
		newSplitHostPortTestCaseRejected("name empty port", "name:"),
		newSplitHostPortTestCaseRejected("name decimal-point port", "name:123.4"),
		newSplitHostPortTestCaseRejected("name negative port", "name:-1"),
		newSplitHostPortTestCaseRejected("name port out of range", "name:65536"),
		newSplitHostPortTestCaseRejected("name non-numeric port", "name:port"),
		newSplitHostPortTestCaseRejected("bracketed IPv6 empty port", "[::1]:"),

		// A host that is not an IP address is a name, and is rejected
		// unless it is a valid one.
		newSplitHostPortTestCaseRejected("empty label", "bad..name"),
		newSplitHostPortTestCaseRejected("leading dot", ".name"),
		newSplitHostPortTestCaseRejected("trailing dot", "name."),
		// idna drops a soft hyphen or a combining grapheme joiner, and
		// the label it leaves empty is rejected.
		newSplitHostPortTestCaseRejected("soft hyphen label", "bad.\u00AD.name"),
		newSplitHostPortTestCaseRejected("combining grapheme joiner label", "bad.\u034F.name"),
		// idna refuses these, the alef symbol only once the mapping has
		// made it a Hebrew letter and the name is decoded.
		newSplitHostPortTestCaseRejected("invalid punycode", "xn--a.name"),
		newSplitHostPortTestCaseRejected("alef symbol label", "aℵ.name"),
		newSplitHostPortTestCaseRejected("mixed direction label", "\u05D0a.name"),
		// A label holds no other character, nor a hyphen at either end.
		newSplitHostPortTestCaseRejected("space", "bad name"),
		newSplitHostPortTestCaseRejected("plus label", "a+b.name"),
		newSplitHostPortTestCaseRejected("leading hyphen", "-name"),
		newSplitHostPortTestCaseRejected("trailing hyphen", "name-"),
		// The hyphen is judged in the label as decoded, as its ASCII
		// form, xn----9o6a for -世, does not show it.
		newSplitHostPortTestCaseRejected("leading hyphen international label", "-世.name"),
		newSplitHostPortTestCaseRejected("trailing hyphen international label", "世-.name"),
		newSplitHostPortTestCaseRejected("leading hyphen punycode label", "xn----9o6a.name"),
		// A label is rejected beyond 63 octets, and a name beyond 253.
		newSplitHostPortTestCaseRejected("64-octet label", label64),
		newSplitHostPortTestCaseRejected("254-octet name", name254),
		// A name whose last label is a number, all digits or "0x" and
		// hexadecimal digits, is rejected unless it is an IP address.
		newSplitHostPortTestCaseRejected("numeric name", "1234"),
		newSplitHostPortTestCaseRejected("out-of-range IPv4", "256.1.1.1"),
		newSplitHostPortTestCaseRejected("numeric last label", "name.1"),
		newSplitHostPortTestCaseRejected("hexadecimal last label", "name.0x1f"),
		newSplitHostPortTestCaseRejected("bare 0x last label", "name.0x"),
		newSplitHostPortTestCaseRejected("hexadecimal IPv4", "0x7f.1"),
		newSplitHostPortTestCaseRejected("full-width hexadecimal IPv4", "０ｘ７ｆ。１"),
		// UTS 46 maps '⩴' into "::=", whose '=' no host holds.
		newSplitHostPortTestCaseRejected("double colon equal", "fe80⩴1"),
		// An empty bracket pair is rejected, with a port or without,
		// where a port alone splits with an empty host.
		newSplitHostPortTestCaseRejected("empty brackets", "[]"),
		newSplitHostPortTestCaseRejected("empty brackets and port", "[]:6060"),

		// A zone follows an IPv6 address, and is not empty. A zone
		// separator after a name starts a zone, so the name is rejected
		// for that.
		newSplitHostPortTestCaseRejected("zone after IPv4", "192.0.2.1%eth0:80"),
		newSplitHostPortTestCaseRejected("zone after a name", "a%b:80"),
		newSplitHostPortTestCaseRejected("percent label", "a%b.name"),
		newSplitHostPortTestCaseRejected("full-width percent label", "a％b.name"),
		newSplitHostPortTestCaseRejected("small percent label", "a﹪b.name"),
		newSplitHostPortTestCaseRejected("empty zone", "[fe80::1%]:80"),
		// The bracket closes at the first ']', leaving the rest to the
		// port, and a zone holds no bracket, colon, zone separator or NUL.
		newSplitHostPortTestCaseRejected("zone with a ']'", "fe80::1%a]"),
		newSplitHostPortTestCaseRejected("zone before a second ']'", "[fe80::1%x]:80]:9"),
		newSplitHostPortTestCaseRejected("zone with a '['", "[fe80::1%a[b]:80"),
		newSplitHostPortTestCaseRejected("zone with a ':'", "[fe80::1%a:b]:80"),
		newSplitHostPortTestCaseRejected("zone with a ':' without brackets", "fe80::1%a:b"),
		newSplitHostPortTestCaseRejected("zone with a zone separator", "[fe80::1%a%b]:80"),
		newSplitHostPortTestCaseRejected("zone with a full-width percent", "[fe80::1%a％b]:80"),
		newSplitHostPortTestCaseRejected("zone with a full-width colon", "[fe80::1%a：b]:80"),
		newSplitHostPortTestCaseRejected("zone with a NUL", "[fe80::1%a\x00b]:80"),

		// Brackets close, followed by nothing or a colon and a port.
		newSplitHostPortTestCaseRejected("incomplete bracketed IPv6", "[::1:1234"),
		newSplitHostPortTestCaseRejected("bracketed IPv6 trailing character", "[::1]x"),

		// The split rejects an empty input.
		newSplitHostPortTestCaseRejected("empty", ""),
	)
}

func TestSplitHostPort(t *testing.T) {
	core.RunTestCases(t, splitHostPortTestCases())
}

func BenchmarkSplitHostPort(b *testing.B) {
	b.Run("name", benchSplitHostPort("example.com:80"))
	b.Run("IPv6 zone", benchSplitHostPort("[fe80::1%eth0]:80"))
	b.Run("full-width IPv6 zone", benchSplitHostPort("[fe80::１%eth0]:80"))
	b.Run("punycode name", benchSplitHostPort("hello.xn--rhqv96g:80"))
}

// benchSplitHostPort splits the input through SplitHostPort, once before
// the timed loop to stop the benchmark where the split fails.
func benchSplitHostPort(hostPort string) func(*testing.B) {
	return func(b *testing.B) {
		if _, _, err := core.SplitHostPort(hostPort); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _, _ = core.SplitHostPort(hostPort)
		}
	}
}

type splitHostPortASCIITestCase struct {
	name     string
	hostPort string
	host     string
	port     string
	rejected bool
}

func (tc splitHostPortASCIITestCase) Name() string {
	return tc.name
}

func (tc splitHostPortASCIITestCase) Test(t *testing.T) {
	host, port, err := core.SplitHostPortASCII(tc.hostPort)

	core.AssertEqual(t, tc.host, host, "host")
	core.AssertEqual(t, tc.port, port, "port")

	if tc.rejected {
		// A rejection names the whole input, which SplitHostPort
		// rejects as well.
		rejection := core.AssertMustErrorAs[*net.AddrError](t, err, "error")
		core.AssertEqual(t, tc.hostPort, rejection.Addr, "error address")
		_, _, err = core.SplitHostPort(tc.hostPort)
		core.AssertError(t, err, "unicode error")
		return
	}

	core.AssertMustNoError(t, err, "error")

	// JoinHostPort joins the host and port again, into a string that
	// splits back into the same pair, and to which SplitHostPort gives
	// the host it gives the input.
	joined, err := core.JoinHostPort(host, port)
	core.AssertMustNoError(t, err, "join error")
	againHost, againPort, err := core.SplitHostPortASCII(joined)
	core.AssertMustNoError(t, err, "resplit error")
	core.AssertEqual(t, host, againHost, "resplit host")
	core.AssertEqual(t, port, againPort, "resplit port")
	want, _, err := core.SplitHostPort(tc.hostPort)
	core.AssertMustNoError(t, err, "unicode error")
	decoded, _, err := core.SplitHostPort(joined)
	core.AssertMustNoError(t, err, "decode error")
	core.AssertEqual(t, want, decoded, "decoded host")
}

// newSplitHostPortASCIITestCase declares an accepted input by the host
// and port it splits into; the port is empty where the input carries
// none.
func newSplitHostPortASCIITestCase(name, hostPort, host, port string) splitHostPortASCIITestCase {
	return splitHostPortASCIITestCase{
		name:     name,
		hostPort: hostPort,
		host:     core.MustNotZeroForTest(host),
		port:     port,
	}
}

// newSplitHostPortASCIITestCasePortOnly declares an accepted input
// carrying a port alone, which splits into an empty host and that port.
func newSplitHostPortASCIITestCasePortOnly(name, hostPort, port string) splitHostPortASCIITestCase {
	return splitHostPortASCIITestCase{
		name:     name,
		hostPort: hostPort,
		host:     "",
		port:     core.MustNotZeroForTest(port),
	}
}

// newSplitHostPortASCIITestCaseRejected declares an input
// SplitHostPortASCII rejects, returning empty strings.
func newSplitHostPortASCIITestCaseRejected(name, hostPort string) splitHostPortASCIITestCase {
	return splitHostPortASCIITestCase{
		name:     name,
		hostPort: hostPort,
		rejected: true,
	}
}

func splitHostPortASCIITestCases() []splitHostPortASCIITestCase {
	return core.S(
		// A name comes back as UTS 46 maps it, in ASCII, the port in
		// canonical form.
		newSplitHostPortASCIITestCase("name and padded port", "Name:0080", "name", "80"),
		newSplitHostPortASCIITestCase("international name", "Hello.世界", "hello.xn--rhqv96g", ""),
		newSplitHostPortASCIITestCase("punycode name", "hello.xn--rhqv96g", "hello.xn--rhqv96g", ""),
		newSplitHostPortASCIITestCase("full-width name", "ｇｏｏｄ.name", "good.name", ""),
		newSplitHostPortASCIITestCase("middle dot", "l·l", "xn--ll-0ea", ""),

		// A label holds letters, digits, '_' and '-'.
		newSplitHostPortASCIITestCase("underscore label", "a_b.name", "a_b.name", ""),
		newSplitHostPortASCIITestCase("double hyphen label", "ab--c.name", "ab--c.name", ""),

		// An IP address comes back in canonical text, a host UTS 46 maps
		// into one included.
		newSplitHostPortASCIITestCase("non-canonical IPv6", "[2001:DB8:0::1]:80", "2001:db8::1", "80"),
		newSplitHostPortASCIITestCase("ideographic full stops IPv4", "１２７。０。０。１:80", "127.0.0.1", "80"),
		// A zone comes back as written, case included, after any of its
		// separators.
		newSplitHostPortASCIITestCase("full-width IPv6 zone", "[fe80::１%ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitHostPortASCIITestCase("full-width percent zone", "[fe80::1％ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitHostPortASCIITestCase("small percent zone", "[fe80::1﹪ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitHostPortASCIITestCase("IPv6 zone without brackets", "fe80::１%ETH0", "fe80::1%ETH0", ""),

		// A port alone splits with an empty host.
		newSplitHostPortASCIITestCasePortOnly("port only", ":6060", "6060"),

		// What SplitHostPort rejects, SplitHostPortASCII rejects, the
		// alef symbol included, which the mapping makes a Hebrew letter
		// whose label fails the bidi rule once decoded.
		newSplitHostPortASCIITestCaseRejected("invalid punycode", "xn--a.name"),
		newSplitHostPortASCIITestCaseRejected("alef symbol label", "aℵ.name"),
		newSplitHostPortASCIITestCaseRejected("leading hyphen punycode label", "xn----9o6a.name"),
		newSplitHostPortASCIITestCaseRejected("numeric name", "1234"),
		newSplitHostPortASCIITestCaseRejected("zone after a name", "a%b:80"),
		newSplitHostPortASCIITestCaseRejected("name non-numeric port", "name:port"),
		newSplitHostPortASCIITestCaseRejected("empty", ""),
	)
}

func TestSplitHostPortASCII(t *testing.T) {
	core.RunTestCases(t, splitHostPortASCIITestCases())
}

func BenchmarkSplitHostPortASCII(b *testing.B) {
	b.Run("name", benchSplitHostPortASCII("example.com:80"))
	b.Run("IPv6 zone", benchSplitHostPortASCII("[fe80::1%eth0]:80"))
	b.Run("full-width IPv6 zone", benchSplitHostPortASCII("[fe80::１%eth0]:80"))
	b.Run("punycode name", benchSplitHostPortASCII("hello.xn--rhqv96g:80"))
}

// benchSplitHostPortASCII splits the input through SplitHostPortASCII,
// once before the timed loop to stop the benchmark where the split
// fails.
func benchSplitHostPortASCII(hostPort string) func(*testing.B) {
	return func(b *testing.B) {
		if _, _, err := core.SplitHostPortASCII(hostPort); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _, _ = core.SplitHostPortASCII(hostPort)
		}
	}
}

type splitAddrPortASCIITestCase struct {
	addr     netip.Addr
	name     string
	addrPort string
	host     string
	port     string
	rejected bool
}

func (tc splitAddrPortASCIITestCase) Name() string {
	return tc.name
}

func (tc splitAddrPortASCIITestCase) Test(t *testing.T) {
	addr, host, port, err := core.SplitAddrPortASCII(tc.addrPort)

	core.AssertEqual(t, tc.addr, addr, "address")
	core.AssertEqual(t, tc.host, host, "host")
	core.AssertEqual(t, tc.port, port, "port")

	if tc.rejected {
		// A rejection names the whole input.
		rejection := core.AssertMustErrorAs[*net.AddrError](t, err, "error")
		core.AssertEqual(t, tc.addrPort, rejection.Addr, "error address")
		return
	}

	core.AssertNoError(t, err, "error")
}

// newSplitAddrPortASCIITestCaseAddr declares an accepted input whose host
// is an IP address, by the address and port it splits into, the host
// being the address's text as given; MustParseAddr refuses an empty
// address.
func newSplitAddrPortASCIITestCaseAddr(name, addrPort, addr, port string) splitAddrPortASCIITestCase {
	return splitAddrPortASCIITestCase{
		addr:     netip.MustParseAddr(addr),
		name:     name,
		addrPort: addrPort,
		host:     addr,
		port:     port,
	}
}

// newSplitAddrPortASCIITestCaseName declares an accepted input whose host
// is a name, by the ASCII name and port it splits into, with the zero
// netip.Addr.
func newSplitAddrPortASCIITestCaseName(name, addrPort, host, port string) splitAddrPortASCIITestCase {
	return splitAddrPortASCIITestCase{
		addr:     netip.Addr{},
		name:     name,
		addrPort: addrPort,
		host:     core.MustNotZeroForTest(host),
		port:     port,
	}
}

// newSplitAddrPortASCIITestCasePortOnly declares an accepted input
// carrying a port alone, which splits into neither address nor host, and
// that port.
func newSplitAddrPortASCIITestCasePortOnly(name, addrPort, port string) splitAddrPortASCIITestCase {
	return splitAddrPortASCIITestCase{
		addr:     netip.Addr{},
		name:     name,
		addrPort: addrPort,
		host:     "",
		port:     core.MustNotZeroForTest(port),
	}
}

// newSplitAddrPortASCIITestCaseRejected declares an input
// SplitAddrPortASCII rejects, returning its zero values.
func newSplitAddrPortASCIITestCaseRejected(name, addrPort string) splitAddrPortASCIITestCase {
	return splitAddrPortASCIITestCase{
		name:     name,
		addrPort: addrPort,
		rejected: true,
	}
}

func splitAddrPortASCIITestCases() []splitAddrPortASCIITestCase {
	return core.S(
		// An IP address comes back as ParseAddr reads it, and as the
		// host in its text, the port in canonical form.
		newSplitAddrPortASCIITestCaseAddr("IPv4 and port", "192.0.2.1:80", "192.0.2.1", "80"),
		newSplitAddrPortASCIITestCaseAddr("IPv4 no port", "192.0.2.1", "192.0.2.1", ""),
		newSplitAddrPortASCIITestCaseAddr("unspecified IPv4 short", "0:80", "0.0.0.0", "80"),
		newSplitAddrPortASCIITestCaseAddr("IPv6 no port", "::1", "::1", ""),
		newSplitAddrPortASCIITestCaseAddr("bracketed IPv6 and padded port", "[2001:DB8::1]:0443", "2001:db8::1", "443"),
		newSplitAddrPortASCIITestCaseAddr("IPv6 zone", "[fe80::1%eth0]:80", "fe80::1%eth0", "80"),
		newSplitAddrPortASCIITestCaseAddr("IPv4-mapped IPv6", "[::ffff:192.0.2.1]:80", "::ffff:192.0.2.1", "80"),

		// A host UTS 46 maps into an IP address comes back as that
		// address.
		newSplitAddrPortASCIITestCaseAddr("ideographic full stops IPv4", "１２７。０。０。１:80", "127.0.0.1", "80"),
		newSplitAddrPortASCIITestCaseAddr("full-width IPv6", "：：１", "::1", ""),
		// A zone comes back as written, case included, after any of its
		// separators.
		newSplitAddrPortASCIITestCaseAddr("full-width IPv6 zone", "[fe80::１%ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitAddrPortASCIITestCaseAddr("full-width percent zone", "[fe80::1％ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitAddrPortASCIITestCaseAddr("small percent zone", "[fe80::1﹪ETH0]:80", "fe80::1%ETH0", "80"),
		newSplitAddrPortASCIITestCaseAddr("IPv6 zone without brackets", "fe80::１%ETH0", "fe80::1%ETH0", ""),

		// Any other host is a name, and comes back as UTS 46 maps it, in
		// ASCII, with no address.
		newSplitAddrPortASCIITestCaseName("name and port", "Name:80", "name", "80"),
		newSplitAddrPortASCIITestCaseName("name no port", "name", "name", ""),
		newSplitAddrPortASCIITestCaseName("international name", "Hello.世界:443", "hello.xn--rhqv96g", "443"),

		// A port alone splits with neither address nor host.
		newSplitAddrPortASCIITestCasePortOnly("port only", ":0080", "80"),

		// A bad port, a bad host or a failed split is rejected.
		newSplitAddrPortASCIITestCaseRejected("name non-numeric port", "name:port"),
		newSplitAddrPortASCIITestCaseRejected("port out of range", "name:65536"),
		newSplitAddrPortASCIITestCaseRejected("invalid punycode", "xn--a.name"),
		// The mapping makes the alef symbol a Hebrew letter, whose label
		// fails the bidi rule once decoded.
		newSplitAddrPortASCIITestCaseRejected("alef symbol label", "aℵ.name"),
		newSplitAddrPortASCIITestCaseRejected("numeric name", "1234"),
		newSplitAddrPortASCIITestCaseRejected("zone after a name", "a%b:80"),
		newSplitAddrPortASCIITestCaseRejected("missing port", "name:"),
		newSplitAddrPortASCIITestCaseRejected("empty", ""),
	)
}

func TestSplitAddrPortASCII(t *testing.T) {
	core.RunTestCases(t, splitAddrPortASCIITestCases())
}

func BenchmarkSplitAddrPortASCII(b *testing.B) {
	b.Run("name", benchSplitAddrPortASCII("example.com:80"))
	b.Run("IPv6 zone", benchSplitAddrPortASCII("[fe80::1%eth0]:80"))
	b.Run("full-width IPv6 zone", benchSplitAddrPortASCII("[fe80::１%eth0]:80"))
	b.Run("punycode name", benchSplitAddrPortASCII("hello.xn--rhqv96g:80"))
}

// benchSplitAddrPortASCII splits the input through SplitAddrPortASCII,
// once before the timed loop to stop the benchmark where the split
// fails.
func benchSplitAddrPortASCII(hostPort string) func(*testing.B) {
	return func(b *testing.B) {
		if _, _, _, err := core.SplitAddrPortASCII(hostPort); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _, _, _ = core.SplitAddrPortASCII(hostPort)
		}
	}
}

type makeHostPortTestCase struct {
	name        string
	hostPort    string
	expected    string
	defaultPort uint16
	rejected    bool
}

func (tc makeHostPortTestCase) Name() string {
	return tc.name
}

func (tc makeHostPortTestCase) Test(t *testing.T) {
	got, err := core.MakeHostPort(tc.hostPort, tc.defaultPort)

	core.AssertEqual(t, tc.expected, got, "host:port")

	if tc.rejected {
		// A rejection names the whole input.
		rejection := core.AssertMustErrorAs[*net.AddrError](t, err, "error")
		core.AssertEqual(t, tc.hostPort, rejection.Addr, "error address")
		return
	}

	core.AssertMustNoError(t, err, "error")

	// The other side splits the result with SplitHostPort, and the host
	// and port it returns join again into the same string.
	host, port, err := core.SplitHostPort(got)
	core.AssertMustNoError(t, err, "split error")
	again, err := core.JoinHostPort(host, port)
	core.AssertMustNoError(t, err, "rejoin error")
	core.AssertEqual(t, got, again, "rejoined host:port")
}

// newMakeHostPortTestCase declares an accepted input by the host:port
// it produces.
func newMakeHostPortTestCase(name, hostPort string, defaultPort uint16, expected string) makeHostPortTestCase {
	return makeHostPortTestCase{
		name:        name,
		hostPort:    hostPort,
		expected:    core.MustNotZeroForTest(expected),
		defaultPort: defaultPort,
	}
}

// newMakeHostPortTestCaseRejected declares an input MakeHostPort
// rejects, returning the empty string.
func newMakeHostPortTestCaseRejected(name, hostPort string, defaultPort uint16) makeHostPortTestCase {
	return makeHostPortTestCase{
		name:        name,
		hostPort:    hostPort,
		defaultPort: defaultPort,
		rejected:    true,
	}
}

func makeHostPortTestCases() []makeHostPortTestCase {
	return core.S(
		// An IP address comes back in canonical text, an IPv6 one
		// bracketed when a port follows it.
		newMakeHostPortTestCase("unspecified IPv4 short", "0", 80, "0.0.0.0:80"),
		newMakeHostPortTestCase("IPv6 bracketed no port", "[::1]", 0, "::1"),
		newMakeHostPortTestCase("IPv6 without brackets default port", "::1", 8080, "[::1]:8080"),
		// An IPv6 address comes back without its zone.
		newMakeHostPortTestCase("IPv6 zone", "[fe80::1%eth0]:80", 0, "[fe80::1]:80"),
		newMakeHostPortTestCase("IPv6 zone no port", "fe80::1%eth0", 0, "fe80::1"),
		newMakeHostPortTestCase("full-width percent zone", "[fe80::1％eth0]:80", 0, "[fe80::1]:80"),
		// A port alone comes back with no host.
		newMakeHostPortTestCase("port only", ":6060", 0, ":6060"),

		// A name comes back cleaned, with its own port, else the
		// default one, else portless.
		newMakeHostPortTestCase("name explicit port", "example.com:80", 443, "example.com:80"),
		newMakeHostPortTestCase("name padded port", "example.com:0080", 443, "example.com:80"),
		newMakeHostPortTestCase("name full-width colon port", "example.com：80", 443, "example.com:80"),
		newMakeHostPortTestCase("name mixed case", "Example.com:80", 443, "example.com:80"),
		newMakeHostPortTestCase("punycode name", "hello.xn--rhqv96g:80", 443, "hello.世界:80"),
		newMakeHostPortTestCase("name default port", "example.com", 443, "example.com:443"),
		newMakeHostPortTestCase("name no port", "example.com", 0, "example.com"),

		// A name UTS 46 maps into an IP address comes back as that
		// address.
		newMakeHostPortTestCase("ideographic full stops IPv4", "１２７。０。０。１", 80, "127.0.0.1:80"),
		newMakeHostPortTestCase("full-width IPv6 zone", "[fe80::１%eth0]:80", 0, "[fe80::1]:80"),
		newMakeHostPortTestCase("vertical colon IPv6", "fe80︓:1", 0, "fe80::1"),

		// What SplitHostPort rejects, MakeHostPort rejects.
		newMakeHostPortTestCaseRejected("empty input", "", 8080),
		newMakeHostPortTestCaseRejected("space", "invalid host", 8080),
		newMakeHostPortTestCaseRejected("word port", "example.com:invalid", 8080),
		newMakeHostPortTestCaseRejected("zone after a name", "a%b:80", 8080),
		newMakeHostPortTestCaseRejected("zone with a ':'", "[fe80::1%a:b]:80", 8080),

		// Port 0 in the input is rejected, in any spelling.
		newMakeHostPortTestCaseRejected("port 0", "example.com:0", 8080),
		newMakeHostPortTestCaseRejected("port 0 padded", "example.com:00", 8080),
		// With no default, port 0 is still rejected, where
		// "example.com" alone comes back portless.
		newMakeHostPortTestCaseRejected("port 0 without default", "example.com:0", 0),
		// The error names the input as given, not as cleaned.
		newMakeHostPortTestCaseRejected("port 0 cleaned name", "Example.com:0", 8080),
		newMakeHostPortTestCaseRejected("port 0 no host", ":0", 8080),
	)
}

func TestMakeHostPort(t *testing.T) {
	core.RunTestCases(t, makeHostPortTestCases())
}

func BenchmarkMakeHostPort(b *testing.B) {
	b.Run("name", benchMakeHostPort("example.com:80"))
	b.Run("IPv6 zone", benchMakeHostPort("[fe80::1%eth0]:80"))
	b.Run("full-width IPv6 zone", benchMakeHostPort("[fe80::１%eth0]:80"))
	b.Run("punycode name", benchMakeHostPort("hello.xn--rhqv96g:80"))
}

// benchMakeHostPort makes the input into an address to advertise, with
// default port 443, once before the timed loop to stop the benchmark
// where MakeHostPort fails.
func benchMakeHostPort(hostPort string) func(*testing.B) {
	return func(b *testing.B) {
		if _, err := core.MakeHostPort(hostPort, 443); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _ = core.MakeHostPort(hostPort, 443)
		}
	}
}

type joinHostPortTestCase struct {
	name     string
	host     string
	port     string
	expected string
	errAddr  string
	rejected bool
}

func (tc joinHostPortTestCase) Name() string {
	return tc.name
}

func (tc joinHostPortTestCase) Test(t *testing.T) {
	got, err := core.JoinHostPort(tc.host, tc.port)

	core.AssertEqual(t, tc.expected, got, "host:port")

	if tc.rejected {
		rejection := core.AssertMustErrorAs[*net.AddrError](t, err, "error")
		core.AssertEqual(t, tc.errAddr, rejection.Addr, "error address")
		return
	}

	core.AssertMustNoError(t, err, "error")

	// SplitHostPort splits the result back into its host and port,
	// which join again into the same string.
	host, port, err := core.SplitHostPort(got)
	core.AssertMustNoError(t, err, "split error")
	again, err := core.JoinHostPort(host, port)
	core.AssertMustNoError(t, err, "rejoin error")
	core.AssertEqual(t, got, again, "rejoined host:port")
}

// newJoinHostPortTestCase declares an accepted pair by the host:port
// it joins into.
func newJoinHostPortTestCase(name, host, port, expected string) joinHostPortTestCase {
	return joinHostPortTestCase{
		name:     name,
		host:     host,
		port:     port,
		expected: core.MustNotZeroForTest(expected),
	}
}

// newJoinHostPortTestCaseRejected declares a pair JoinHostPort rejects,
// returning the empty string, by the address its error names.
func newJoinHostPortTestCaseRejected(name, host, port, errAddr string) joinHostPortTestCase {
	return joinHostPortTestCase{
		name:     name,
		host:     host,
		port:     port,
		errAddr:  errAddr,
		rejected: true,
	}
}

func joinHostPortTestCases() []joinHostPortTestCase {
	return core.S(
		// An IP address joins in canonical text, an IPv6 one bracketed
		// when a port follows it.
		newJoinHostPortTestCase("IPv6 with port", "::1", "8080", "[::1]:8080"),
		newJoinHostPortTestCase("IPv6 no port", "::1", "", "::1"),
		newJoinHostPortTestCase("non-canonical IPv6 with port", "2001:DB8:0::1", "80", "[2001:db8::1]:80"),
		newJoinHostPortTestCase("non-canonical IPv6 no port", "2001:DB8:0::1", "", "2001:db8::1"),
		newJoinHostPortTestCase("IPv6 zone", "fe80::1%eth0", "80", "[fe80::1%eth0]:80"),
		newJoinHostPortTestCase("IPv4 with port", "192.0.2.1", "80", "192.0.2.1:80"),
		newJoinHostPortTestCase("IPv4 no port", "192.0.2.1", "", "192.0.2.1"),
		newJoinHostPortTestCase("unspecified IPv4 short", "0", "80", "0.0.0.0:80"),
		newJoinHostPortTestCase("IPv4-mapped IPv6 with port", "::ffff:192.0.2.1", "80", "[::ffff:192.0.2.1]:80"),

		// A name joins cleaned, the port in canonical form.
		newJoinHostPortTestCase("name with port", "example.com", "443", "example.com:443"),
		newJoinHostPortTestCase("name no port", "example.com", "", "example.com"),
		newJoinHostPortTestCase("name mixed case with port", "Example.com", "443", "example.com:443"),
		newJoinHostPortTestCase("name mixed case no port", "Example.com", "", "example.com"),
		newJoinHostPortTestCase("punycode name", "hello.xn--rhqv96g", "443", "hello.世界:443"),
		newJoinHostPortTestCase("padded port", "example.com", "0080", "example.com:80"),

		// A name UTS 46 maps into an IP address joins as that address,
		// an IPv6 one bracketed when a port follows it.
		newJoinHostPortTestCase("full-width IPv6 with port", "：：１", "80", "[::1]:80"),
		newJoinHostPortTestCase("vertical colon IPv6", "fe80︓:1", "80", "[fe80::1]:80"),
		newJoinHostPortTestCase("full-width IPv6 zone", "fe80::１%eth0", "80", "[fe80::1%eth0]:80"),

		// A zone splits off at a zone separator, and joins as written,
		// case included, after a '%', where the address before it goes
		// through UTS 46.
		newJoinHostPortTestCase("IPv6 zone in capitals", "fe80::1%ETH0", "80", "[fe80::1%ETH0]:80"),
		newJoinHostPortTestCase("full-width IPv6 zone in capitals", "fe80::１%ETH0", "80", "[fe80::1%ETH0]:80"),
		newJoinHostPortTestCase("full-width percent zone", "fe80::1％ETH0", "80", "[fe80::1%ETH0]:80"),
		newJoinHostPortTestCase("IPv6 zone no port", "fe80::1%ETH0", "", "fe80::1%ETH0"),

		// An empty host joins as a port alone.
		newJoinHostPortTestCase("port only", "", "8080", ":8080"),

		// Port 0 joins, where MakeHostPort rejects it in its input.
		newJoinHostPortTestCase("port 0", "example.com", "0", "example.com:0"),

		// A rejected host is named alone, before the port is read.
		newJoinHostPortTestCaseRejected("empty host and port", "", "", ""),
		newJoinHostPortTestCaseRejected("space", "invalid host", "8080", "invalid host"),
		newJoinHostPortTestCaseRejected("space and word port", "invalid host", "invalid", "invalid host"),
		newJoinHostPortTestCaseRejected("zone after a name", "a%b", "80", "a%b"),
		newJoinHostPortTestCaseRejected("zone after IPv4", "192.0.2.1%eth0", "80", "192.0.2.1%eth0"),
		// A zone separator needs an address before it and a zone after
		// it, and a zone holds no bracket, colon, zone separator or NUL.
		newJoinHostPortTestCaseRejected("zone alone", "%eth0", "80", "%eth0"),
		newJoinHostPortTestCaseRejected("empty zone", "fe80::1%", "80", "fe80::1%"),
		newJoinHostPortTestCaseRejected("zone with a ']'", "fe80::1%a]b", "80", "fe80::1%a]b"),
		newJoinHostPortTestCaseRejected("zone with a '['", "fe80::1%a[b", "80", "fe80::1%a[b"),
		newJoinHostPortTestCaseRejected("zone with a ':'", "fe80::1%a:b", "80", "fe80::1%a:b"),
		newJoinHostPortTestCaseRejected("zone with a zone separator", "fe80::1%a%b", "80", "fe80::1%a%b"),
		newJoinHostPortTestCaseRejected("zone with a NUL", "fe80::1%a\x00b", "80", "fe80::1%a\x00b"),
		// Brackets and a port belong to a host:port string, not to a
		// host.
		newJoinHostPortTestCaseRejected("bracketed IPv6 host", "[::1]", "8080", "[::1]"),
		newJoinHostPortTestCaseRejected("name and port as the host", "example.com:80", "443", "example.com:80"),
		newJoinHostPortTestCaseRejected("full-width colon port as the host", "example.com：80", "443", "example.com：80"),
		newJoinHostPortTestCaseRejected("IPv4 and port as the host", "192.0.2.1:80", "443", "192.0.2.1:80"),
		newJoinHostPortTestCaseRejected("bracketed IPv6 and port as the host", "[::1]:80", "443", "[::1]:80"),
		newJoinHostPortTestCaseRejected("port as the host", ":80", "443", ":80"),
		newJoinHostPortTestCaseRejected("missing port in the host", "example.com:", "443", "example.com:"),

		// A rejected port is named alone, as a port alone is written.
		newJoinHostPortTestCaseRejected("negative port", "example.com", "-1", ":-1"),
		newJoinHostPortTestCaseRejected("port 65536", "example.com", "65536", ":65536"),
		newJoinHostPortTestCaseRejected("word port mixed case", "Example.com", "invalid", ":invalid"),
		newJoinHostPortTestCaseRejected("word port IPv6", "::1", "invalid", ":invalid"),
		newJoinHostPortTestCaseRejected("word port no host", "", "invalid", ":invalid"),
	)
}

func TestJoinHostPort(t *testing.T) {
	core.RunTestCases(t, joinHostPortTestCases())
}

func BenchmarkJoinHostPort(b *testing.B) {
	b.Run("name", benchJoinHostPort("example.com"))
	b.Run("IPv6 zone", benchJoinHostPort("fe80::1%eth0"))
	b.Run("full-width IPv6 zone", benchJoinHostPort("fe80::１%eth0"))
	b.Run("punycode name", benchJoinHostPort("hello.xn--rhqv96g"))
}

// benchJoinHostPort joins the host with port 80, once before the timed
// loop to stop the benchmark where the join fails.
func benchJoinHostPort(host string) func(*testing.B) {
	return func(b *testing.B) {
		if _, err := core.JoinHostPort(host, "80"); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _ = core.JoinHostPort(host, "80")
		}
	}
}
