package core

// cspell:words benchstat

import (
	"net"
	"strings"
	"testing"
	"unicode/utf8"
)

var (
	_ TestCase = parseHostPortTestCase{}
	_ TestCase = parseHostTestCase{}
)

type parseHostPortTestCase struct {
	name     string
	hostPort string
	host     string
	zone     string
	port     string
	rejected bool
}

func (tc parseHostPortTestCase) Name() string {
	return tc.name
}

func (tc parseHostPortTestCase) Test(t *testing.T) {
	var text hostPortText
	err := parseHostPort(&text, tc.hostPort)

	AssertEqual(t, tc.host, text.host, "host")
	AssertEqual(t, tc.zone, text.zone, "zone")
	AssertEqual(t, tc.port, text.port, "port")

	// The port's number is the one canonicalPort reads in its text.
	_, n, ok := canonicalPort(text.port)
	AssertEqual(t, n, text.portNumber, "port number")
	AssertEqual(t, ok, text.validPort, "valid port")

	if tc.rejected {
		// A rejection names the whole input.
		rejection := AssertMustErrorAs[*net.AddrError](t, err, "error")
		AssertEqual(t, tc.hostPort, rejection.Addr, "error address")
		return
	}

	AssertNoError(t, err, "error")
}

// newParseHostPortTestCase declares an accepted input without a zone by
// the host and port it splits into, each empty where the input carries
// none.
func newParseHostPortTestCase(name, hostPort, host, port string) parseHostPortTestCase {
	return parseHostPortTestCase{
		name:     name,
		hostPort: MustNotZeroForTest(hostPort),
		host:     host,
		zone:     "",
		port:     port,
	}
}

// newParseHostPortTestCaseZone declares an accepted input carrying a
// zone by the host, zone and port it splits into, the port empty where
// the input carries none.
func newParseHostPortTestCaseZone(name, hostPort, host, zone, port string) parseHostPortTestCase {
	return parseHostPortTestCase{
		name:     name,
		hostPort: MustNotZeroForTest(hostPort),
		host:     host,
		zone:     MustNotZeroForTest(zone),
		port:     port,
	}
}

// newParseHostPortTestCaseRejected declares an input
// parseHostPort rejects, returning empty strings.
func newParseHostPortTestCaseRejected(name, hostPort string) parseHostPortTestCase {
	return parseHostPortTestCase{
		name:     name,
		hostPort: hostPort,
		rejected: true,
	}
}

func parseHostPortTestCases() []parseHostPortTestCase {
	return S(
		// The runes UTS 46 maps into ':' count towards the two ':' of an
		// IPv6 address without brackets, which is read whole, as written,
		// and one separates a port where ':' does: as the only colon, or
		// after the ']'.
		newParseHostPortTestCase("full-width IPv6 trailing group", "：：１:80", "：：１:80", ""),
		newParseHostPortTestCase("full-width colon port", "name：80", "name", "80"),
		newParseHostPortTestCase("small colon port", "name﹕80", "name", "80"),
		newParseHostPortTestCase("vertical colon port", "name︓80", "name", "80"),
		newParseHostPortTestCase("full-width colon port only", "：80", "", "80"),
		newParseHostPortTestCase("bracketed full-width colon port", "[::1]：80", "::1", "80"),
		newParseHostPortTestCase("bracketed vertical colon port", "[::1]︓80", "::1", "80"),
		newParseHostPortTestCaseZone("zone and full-width colon port", "a%b：80", "a", "b", "80"),

		// A host splits from its port, brackets removed, and neither is
		// checked.
		newParseHostPortTestCase("name", "name", "name", ""),
		newParseHostPortTestCase("name and port", "name:80", "name", "80"),
		newParseHostPortTestCase("name and word port", "name:port", "name", "port"),
		newParseHostPortTestCase("port only", ":80", "", "80"),
		newParseHostPortTestCase("bracketed IPv6", "[::1]", "::1", ""),
		newParseHostPortTestCase("bracketed IPv6 and port", "[::1]:80", "::1", "80"),
		newParseHostPortTestCase("bracketed name and port", "[name]:80", "name", "80"),
		// An IPv6 address without brackets is read whole, its last group
		// included.
		newParseHostPortTestCase("IPv6 trailing group", "::1:80", "::1:80", ""),

		// A port comes back as written, its number read where its text is
		// one within 16 bits.
		newParseHostPortTestCase("padded port", "name:0080", "name", "0080"),
		newParseHostPortTestCase("port of zeros", "name:000", "name", "000"),
		newParseHostPortTestCase("highest port", "name:65535", "name", "65535"),
		newParseHostPortTestCase("port past 16 bits", "name:65536", "name", "65536"),
		newParseHostPortTestCase("port past 64 bits", "name:99999999999999999999", "name", "99999999999999999999"),
		newParseHostPortTestCase("signed port", "name:+80", "name", "+80"),

		// A ']' or a '%' separates nothing where no '[' opens the input,
		// nor after the ']' or the ':' before the port; and a byte of a
		// wider rune, valid or not, is no separator.
		newParseHostPortTestCase("']' in a name", "a]b:80", "a]b", "80"),
		newParseHostPortTestCase("'%' in a bracketed port", "[::1]:8%0", "::1", "8%0"),
		newParseHostPortTestCase("'%' in a port", "a:8%0", "a", "8%0"),
		newParseHostPortTestCaseZone("invalid byte before a zone", "a\xef%b:80", "a\xef", "b", "80"),
		newParseHostPortTestCase("invalid byte before a port", "a\xef:80", "a\xef", "80"),

		// A zone splits off as written, case included, so that the
		// mapping the host goes through later cannot fold it. The
		// address before it is left as given too.
		newParseHostPortTestCaseZone("bracketed zone", "[fe80::1%ETH0]:80", "fe80::1", "ETH0", "80"),
		newParseHostPortTestCaseZone("bracketed zone no port", "[fe80::1%ETH0]", "fe80::1", "ETH0", ""),
		newParseHostPortTestCaseZone("zone without brackets", "fe80::1%ETH0", "fe80::1", "ETH0", ""),
		newParseHostPortTestCaseZone("full-width address zone", "[fe80::１%ETH0]:80", "fe80::１", "ETH0", "80"),

		// The runes UTS 46 maps into '%' separate a zone as '%' does.
		newParseHostPortTestCaseZone("full-width percent zone", "[fe80::1％ETH0]:80", "fe80::1", "ETH0", "80"),
		newParseHostPortTestCaseZone("small percent zone", "[fe80::1﹪ETH0]:80", "fe80::1", "ETH0", "80"),
		newParseHostPortTestCaseZone("full-width percent after a name", "a％b.name", "a", "b.name", ""),
		newParseHostPortTestCaseZone("small percent after a name", "a﹪b.name", "a", "b.name", ""),

		// The parser checks no character of a zone but a bracket, a colon,
		// a zone separator and NUL: in brackets it runs to the first
		// ']', and without them to the end, or to the colon where the
		// input holds no other.
		newParseHostPortTestCaseZone("zone with a space", "[fe80::1%Ethernet 2]:80", "fe80::1", "Ethernet 2", "80"),
		newParseHostPortTestCaseZone("zone after a name", "a%b:80", "a", "b", "80"),
		newParseHostPortTestCaseZone("zone after a name no port", "a%b.name", "a", "b.name", ""),
		// The bracket closes at the first ']', leaving the rest to the
		// port, whose check refuses it.
		newParseHostPortTestCaseZone("zone before a second ']'", "[fe80::1%x]:80]:9", "fe80::1", "x", "80]:9"),

		// A zone separator needs an address before it and a zone after
		// it.
		newParseHostPortTestCaseRejected("zone alone", "%eth0"),
		newParseHostPortTestCaseRejected("zone alone in brackets", "[%eth0]"),
		newParseHostPortTestCaseRejected("empty zone", "fe80::1%"),
		newParseHostPortTestCaseRejected("empty zone before port", "a%:80"),
		newParseHostPortTestCaseRejected("empty bracketed zone", "[fe80::1%]"),
		newParseHostPortTestCaseRejected("empty full-width percent zone", "fe80::1％"),
		newParseHostPortTestCaseRejected("full-width percent zone alone", "％eth0"),

		// A zone holds no ']', which would not split back joined in
		// brackets, no '[', which net.SplitHostPort refuses there, no
		// ':', which no Linux interface name holds, nor a rune UTS 46
		// maps into one, read as a ':', no zone separator, and no NUL.
		newParseHostPortTestCaseRejected("zone with a ']'", "fe80::1%a]"),
		newParseHostPortTestCaseRejected("zone with a ']' before port", "a%b]:80"),
		newParseHostPortTestCaseRejected("zone with a '['", "fe80::1%a[b"),
		newParseHostPortTestCaseRejected("bracketed zone with a '['", "[fe80::1%a[b]:80"),
		newParseHostPortTestCaseRejected("zone with a ':'", "fe80::1%a:b"),
		newParseHostPortTestCaseRejected("bracketed zone with a ':'", "[fe80::1%a:b]:80"),
		newParseHostPortTestCaseRejected("zone with a zone separator", "[fe80::1%a%b]:80"),
		newParseHostPortTestCaseRejected("zone with a full-width percent", "fe80::1%a％b"),
		newParseHostPortTestCaseRejected("zone with a small percent", "[fe80::1%a﹪b]"),
		newParseHostPortTestCaseRejected("zone with a NUL", "[fe80::1%a\x00b]:80"),
		newParseHostPortTestCaseRejected("zone with a full-width colon", "fe80::1%a：b"),
		newParseHostPortTestCaseRejected("bracketed zone with a small colon", "[fe80::1%a﹕b]:80"),
		newParseHostPortTestCaseRejected("zone with a vertical colon", "fe80::1%a︓b"),

		// A colon carries a port, and brackets close, followed by nothing
		// or a colon and a port.
		newParseHostPortTestCaseRejected("name empty port", "name:"),
		newParseHostPortTestCaseRejected("bracketed empty port", "[::1]:"),
		newParseHostPortTestCaseRejected("name empty full-width colon port", "name："),
		newParseHostPortTestCaseRejected("name empty small colon port", "name﹕"),
		newParseHostPortTestCaseRejected("bracketed empty vertical colon port", "[::1]︓"),
		newParseHostPortTestCaseRejected("unclosed brackets", "[::1"),
		newParseHostPortTestCaseRejected("unclosed bracketed zone", "[fe80::1%eth0"),
		newParseHostPortTestCaseRejected("empty brackets", "[]"),
		newParseHostPortTestCaseRejected("bracketed trailing character", "[::1]x"),

		// The parser rejects an empty input.
		newParseHostPortTestCaseRejected("empty", ""),
	)
}

func TestParseHostPort(t *testing.T) {
	RunTestCases(t, parseHostPortTestCases())
}

// TestZoneSeparators states that the runes nameProfile maps into a '%'
// are '%', '﹪' and '％', and that scanHostPort separates a zone at each
// of them, so that a change in the mapping turning another rune into a
// '%', which would fold the zone after it, fails here.
func TestZoneSeparators(t *testing.T) {
	mapped := runesMappedInto("%")
	AssertSliceEqual(t, S('%', '﹪', '％'), mapped, "runes mapped to percent")

	for _, r := range mapped {
		var text hostPortText
		err := scanHostPort(&text, "fe80::1"+string(r)+"x")
		AssertNoError(t, err, "error after %q", r)
		AssertEqual(t, "x", text.zone, "zone after %q", r)
	}
}

// TestColonRunes states that the runes nameProfile maps into text
// holding a ':' are ':', '⩴', '︓', '﹕' and '：', and that scanHostPort
// takes those mapped into exactly a ':' as one, separating a port and
// counting towards the two ':' of an IPv6 address without brackets, so
// that a change in the mapping turning another rune into one, which
// would leave the port in the host, fails here. '⩴' maps into "::=",
// whose '=' no host holds, so the splits refuse it after the mapping,
// and scanHostPort takes it as no colon.
func TestColonRunes(t *testing.T) {
	mapped := runesMappedInto(":")
	AssertSliceEqual(t, S(':', '⩴', '︓', '﹕', '：'), mapped, "runes mapped to a colon")

	for _, r := range mapped {
		s, _ := nameProfile.ToASCII(string(r))
		testColonRune(t, r, s == ":")
	}
}

// testColonRune checks that scanHostPort takes r as a colon or as none:
// as one, it separates a port, and makes the ':' before a port a second
// colon.
func testColonRune(t *testing.T, r rune, colon bool) {
	t.Helper()

	var port, count hostPortText
	err := scanHostPort(&port, "x"+string(r)+"80")
	AssertNoError(t, err, "error around %q", r)
	AssertEqual(t, colon, port.port == "80", "%q separating a port", r)

	err = scanHostPort(&count, string(r)+"x:80")
	AssertNoError(t, err, "error before %q", r)
	AssertEqual(t, colon, count.port == "", "%q counted", r)
}

// runesMappedInto returns, in order, the runes nameProfile maps into
// text holding sub.
func runesMappedInto(sub string) []rune {
	var mapped []rune
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			// surrogate, no rune of a string
			continue
		}

		// ToASCII returns what it mapped even where it refuses the
		// result, and the mapping is what turns a rune into sub.
		s, _ := nameProfile.ToASCII(string(r))
		if strings.Contains(s, sub) {
			mapped = append(mapped, r)
		}
	}
	return mapped
}

// BenchmarkParseHostPort measures parseHostPort alone, on the inputs of
// the split benchmarks, under impl=core, beside net.SplitHostPort on the
// same input under impl=net, so benchstat -col /impl compares the two.
func BenchmarkParseHostPort(b *testing.B) {
	b.Run("name/impl=core", benchParseHostPort("example.com:80"))
	b.Run("name/impl=net", benchNetSplitHostPort("example.com:80"))
	b.Run("IPv6 zone/impl=core", benchParseHostPort("[fe80::1%eth0]:80"))
	b.Run("IPv6 zone/impl=net", benchNetSplitHostPort("[fe80::1%eth0]:80"))
	b.Run("full-width IPv6 zone/impl=core", benchParseHostPort("[fe80::１%eth0]:80"))
	b.Run("full-width IPv6 zone/impl=net", benchNetSplitHostPort("[fe80::１%eth0]:80"))
	b.Run("punycode name/impl=core", benchParseHostPort("hello.xn--rhqv96g:80"))
	b.Run("punycode name/impl=net", benchNetSplitHostPort("hello.xn--rhqv96g:80"))
	b.Run("long name/impl=core", benchParseHostPort(benchLongName+":80"))
	b.Run("long name/impl=net", benchNetSplitHostPort(benchLongName+":80"))
}

// benchLongName is a name long enough for a parser's cost per byte to
// show beside its cost per call.
const benchLongName = "a-rather-long-host-name.of-several-labels.example.com"

// benchParseHostPort reads the input through parseHostPort, once before
// the timed loop to stop the benchmark where the parse fails.
func benchParseHostPort(hostPort string) func(*testing.B) {
	return func(b *testing.B) {
		var text hostPortText
		if err := parseHostPort(&text, hostPort); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_ = parseHostPort(&text, hostPort)
		}
	}
}

// benchNetSplitHostPort splits the input through net.SplitHostPort, once
// before the timed loop to stop the benchmark where the split fails.
func benchNetSplitHostPort(hostPort string) func(*testing.B) {
	return func(b *testing.B) {
		if _, _, err := net.SplitHostPort(hostPort); err != nil {
			b.Fatal(err)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _, _ = net.SplitHostPort(hostPort)
		}
	}
}

type parseHostTestCase struct {
	name     string
	host     string
	zone     string
	rejected bool
}

func (tc parseHostTestCase) Name() string {
	return tc.name
}

func (tc parseHostTestCase) Test(t *testing.T) {
	host, zone, ok := parseHost(tc.host)

	AssertEqual(t, tc.zone, zone, "zone")

	if tc.rejected {
		// A rejection returns no host.
		AssertFalse(t, ok, "ok")
		AssertEqual(t, "", host, "host")
		return
	}

	// An accepted host comes back as given, with its zone.
	if zone != "" {
		host += "%" + zone
	}
	AssertTrue(t, ok, "ok")
	AssertEqual(t, tc.host, host, "host")
}

// newParseHostTestCase declares a host without a zone parseHost
// accepts.
func newParseHostTestCase(name, host string) parseHostTestCase {
	return parseHostTestCase{
		name: name,
		host: MustNotZeroForTest(host),
		zone: "",
	}
}

// newParseHostTestCaseZone declares a host carrying a zone parseHost
// accepts, by the zone it splits off.
func newParseHostTestCaseZone(name, host, zone string) parseHostTestCase {
	return parseHostTestCase{
		name: name,
		host: MustNotZeroForTest(host),
		zone: MustNotZeroForTest(zone),
	}
}

// newParseHostTestCaseRejected declares a host parseHost rejects.
func newParseHostTestCaseRejected(name, host string) parseHostTestCase {
	return parseHostTestCase{
		name:     name,
		host:     host,
		zone:     "",
		rejected: true,
	}
}

func parseHostTestCases() []parseHostTestCase {
	return S(
		// A host comes back unchecked.
		newParseHostTestCase("name", "name"),
		newParseHostTestCase("IPv4", "192.0.2.1"),
		newParseHostTestCase("IPv6", "::1"),
		newParseHostTestCase("space", "invalid host"),
		// An IPv6 address without brackets is read whole, its last group
		// included.
		newParseHostTestCase("IPv6 trailing group", "::1:80"),

		// The runes UTS 46 maps into ':' are colons: two of them make an
		// IPv6 address, left as written, and one separates a port, which
		// a host refuses.
		newParseHostTestCase("full-width IPv6", "：：１"),
		newParseHostTestCaseRejected("full-width colon and port", "name：80"),
		newParseHostTestCaseRejected("small colon and port", "name﹕80"),
		newParseHostTestCaseRejected("vertical colon and port", "name︓80"),

		// A zone splits off as written, and comes back unchecked but for
		// a bracket, a colon, a zone separator and NUL. Its separator needs
		// an address before it and a zone after it.
		newParseHostTestCaseZone("IPv6 zone", "fe80::1%ETH0", "ETH0"),
		newParseHostTestCaseZone("zone after a name", "a%b", "b"),
		newParseHostTestCaseRejected("zone with a ']'", "fe80::1%a]b"),
		newParseHostTestCaseRejected("zone alone", "%eth0"),
		newParseHostTestCaseRejected("empty zone", "fe80::1%"),

		// Brackets and a port belong to a host:port string, not to a
		// host.
		newParseHostTestCaseRejected("bracketed IPv6", "[::1]"),
		newParseHostTestCaseRejected("bracketed IPv6 and port", "[::1]:80"),
		newParseHostTestCaseRejected("bracketed name and port", "[name]:80"),
		newParseHostTestCaseRejected("name and port", "name:80"),
		newParseHostTestCaseRejected("name and word port", "name:port"),
		newParseHostTestCaseRejected("port only", ":80"),
		newParseHostTestCaseRejected("zone and port", "a%b:80"),

		// The parser rejects broken syntax and an empty host.
		newParseHostTestCaseRejected("name empty port", "name:"),
		newParseHostTestCaseRejected("bracketed empty port", "[::1]:"),
		newParseHostTestCaseRejected("unclosed brackets", "[::1"),
		newParseHostTestCaseRejected("empty brackets", "[]"),
		newParseHostTestCaseRejected("bracketed trailing character", "[::1]x"),
		newParseHostTestCaseRejected("empty", ""),
	)
}

func TestParseHost(t *testing.T) {
	RunTestCases(t, parseHostTestCases())
}

// BenchmarkParseHost measures parseHost alone, on the hosts of the join
// benchmarks.
func BenchmarkParseHost(b *testing.B) {
	b.Run("name", benchParseHost("example.com"))
	b.Run("IPv6 zone", benchParseHost("fe80::1%eth0"))
	b.Run("full-width IPv6 zone", benchParseHost("fe80::１%eth0"))
	b.Run("punycode name", benchParseHost("hello.xn--rhqv96g"))
	b.Run("long name", benchParseHost(benchLongName))
}

// benchParseHost reads the host through parseHost, once before the
// timed loop to stop the benchmark where the parse fails.
func benchParseHost(host string) func(*testing.B) {
	return func(b *testing.B) {
		if _, _, ok := parseHost(host); !ok {
			b.Fatalf("%q refused", host)
		}

		b.ReportAllocs()
		for b.Loop() {
			_, _, _ = parseHost(host)
		}
	}
}
