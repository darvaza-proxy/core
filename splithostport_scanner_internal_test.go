package core

import (
	"net"
	"testing"
)

var _ TestCase = parseHostPortTestCase{}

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
