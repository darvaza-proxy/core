package core

import (
	"net"
	"testing"
)

var (
	_ TestCase = parseHostPortTestCase{}
	_ TestCase = parseHostTestCase{}
)

type parseHostPortTestCase struct {
	name     string
	hostPort string
	host     string
	port     string
	rejected bool
}

func (tc parseHostPortTestCase) Name() string {
	return tc.name
}

func (tc parseHostPortTestCase) Test(t *testing.T) {
	host, port, err := parseHostPort(tc.hostPort)

	AssertEqual(t, tc.host, host, "host")
	AssertEqual(t, tc.port, port, "port")

	if tc.rejected {
		// A rejection names the whole input.
		rejection := AssertMustErrorAs[*net.AddrError](t, err, "error")
		AssertEqual(t, tc.hostPort, rejection.Addr, "error address")
		return
	}

	AssertNoError(t, err, "error")
}

// newParseHostPortTestCase declares an accepted input by the host and
// port it splits into, each empty where the input carries none.
func newParseHostPortTestCase(name, hostPort, host, port string) parseHostPortTestCase {
	return parseHostPortTestCase{
		name:     name,
		hostPort: MustNotZeroForTest(hostPort),
		host:     host,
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
		// The runes UTS 46 maps into ':' are no separators to the parser,
		// which leaves them in the host as written.
		newParseHostPortTestCase("full-width IPv6 and port", "：：１:80", "：：１", "80"),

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

		// A ':' carries a port, and brackets close, followed by nothing
		// or a ':' and a port.
		newParseHostPortTestCaseRejected("name empty port", "name:"),
		newParseHostPortTestCaseRejected("bracketed empty port", "[::1]:"),
		newParseHostPortTestCaseRejected("unclosed brackets", "[::1"),
		newParseHostPortTestCaseRejected("empty brackets", "[]"),
		newParseHostPortTestCaseRejected("bracketed trailing character", "[::1]x"),

		// The parser rejects an empty input.
		newParseHostPortTestCaseRejected("empty", ""),
	)
}

func TestParseHostPort(t *testing.T) {
	RunTestCases(t, parseHostPortTestCases())
}

type parseHostTestCase struct {
	name     string
	host     string
	rejected bool
}

func (tc parseHostTestCase) Name() string {
	return tc.name
}

func (tc parseHostTestCase) Test(t *testing.T) {
	host, ok := parseHost(tc.host)

	if tc.rejected {
		// A rejection returns no host.
		AssertFalse(t, ok, "ok")
		AssertEqual(t, "", host, "host")
		return
	}

	// An accepted host comes back as given.
	AssertTrue(t, ok, "ok")
	AssertEqual(t, tc.host, host, "host")
}

// newParseHostTestCase declares a host parseHost accepts.
func newParseHostTestCase(name, host string) parseHostTestCase {
	return parseHostTestCase{
		name: name,
		host: MustNotZeroForTest(host),
	}
}

// newParseHostTestCaseRejected declares a host parseHost rejects.
func newParseHostTestCaseRejected(name, host string) parseHostTestCase {
	return parseHostTestCase{
		name:     name,
		host:     host,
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

		// The runes UTS 46 maps into ':' are no separators to the parser,
		// which leaves them in the host.
		newParseHostTestCase("full-width IPv6", "：：１"),
		newParseHostTestCase("full-width colon and port", "name：80"),

		// Brackets and a port belong to a host:port string, not to a
		// host.
		newParseHostTestCaseRejected("bracketed IPv6", "[::1]"),
		newParseHostTestCaseRejected("bracketed IPv6 and port", "[::1]:80"),
		newParseHostTestCaseRejected("bracketed name and port", "[name]:80"),
		newParseHostTestCaseRejected("name and port", "name:80"),
		newParseHostTestCaseRejected("name and word port", "name:port"),
		newParseHostTestCaseRejected("port only", ":80"),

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
