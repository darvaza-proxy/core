package core

import (
	"net"
	"testing"
	"unicode/utf8"
)

// Compile-time verification that test case types implement TestCase interface
var (
	_ TestCase = isNumericLabelTestCase{}
	_ TestCase = setHostTestCase{}
	_ TestCase = splitLastRuneTestCase{}
)

type isNumericLabelTestCase struct {
	name     string
	label    string
	expected bool
}

func (tc isNumericLabelTestCase) Name() string {
	return tc.name
}

func (tc isNumericLabelTestCase) Test(t *testing.T) {
	AssertEqual(t, tc.expected, isNumericLabel(tc.label), "numeric")
}

// newIsNumericLabelTestCaseNumber declares a label isNumericLabel reads
// as a number.
func newIsNumericLabelTestCaseNumber(name, label string) isNumericLabelTestCase {
	return isNumericLabelTestCase{
		name:     name,
		label:    MustNotZeroForTest(label),
		expected: true,
	}
}

// newIsNumericLabelTestCaseNotNumber declares a label isNumericLabel
// does not read as a number.
func newIsNumericLabelTestCaseNotNumber(name, label string) isNumericLabelTestCase {
	return isNumericLabelTestCase{
		name:     name,
		label:    label,
		expected: false,
	}
}

func isNumericLabelTestCases() []isNumericLabelTestCase {
	return S(
		// A number is one or more digits, or "0x" followed by
		// hexadecimal digits, none at all included.
		newIsNumericLabelTestCaseNumber("digits", "123"),
		newIsNumericLabelTestCaseNumber("hexadecimal", "0x1f"),
		newIsNumericLabelTestCaseNumber("bare 0x", "0x"),

		// Anything else is not a number, an empty label included.
		newIsNumericLabelTestCaseNotNumber("letters", "name"),
		newIsNumericLabelTestCaseNotNumber("non-hexadecimal 0x", "0xg"),
		newIsNumericLabelTestCaseNotNumber("empty", ""),
	)
}

func TestIsNumericLabel(t *testing.T) {
	RunTestCases(t, isNumericLabelTestCases())
}

// TestAddrErr states what addrErr hands its callers: a *net.AddrError
// carrying its two arguments in the two fields.
func TestAddrErr(t *testing.T) {
	err := addrErr("invalid.address", "test error")

	got := AssertMustErrorAs[*net.AddrError](t, err, "addrErr")
	AssertEqual(t, "invalid.address", got.Addr, "Addr")
	AssertEqual(t, "test error", got.Err, "Err")
}

type setHostTestCase struct {
	name     string
	host     string
	zone     string
	addr     string
	rejected bool
}

func (tc setHostTestCase) Name() string {
	return tc.name
}

func (tc setHostTestCase) Test(t *testing.T) {
	var hp hostPortParts
	AssertMustTrue(t, hp.setPort("80"), "port")
	before := hp

	ok := hp.setHost(tc.host, tc.zone)

	if tc.rejected {
		// A rejection leaves the parts as they were.
		AssertFalse(t, ok, "ok")
		AssertEqual(t, before, hp, "parts")
		return
	}

	AssertTrue(t, ok, "ok")
	addr, isAddr := hp.Addr()
	AssertTrue(t, isAddr, "is address")
	AssertEqual(t, tc.addr, addr.String(), "address")
}

// newSetHostTestCase declares an IP address, and any zone, setHost
// accepts, by the address it fills in, the zone put on it.
func newSetHostTestCase(name, host, zone, addr string) setHostTestCase {
	return setHostTestCase{
		name: name,
		host: MustNotZeroForTest(host),
		zone: zone,
		addr: MustNotZeroForTest(addr),
	}
}

// newSetHostTestCaseRejected declares a host and zone setHost rejects.
func newSetHostTestCaseRejected(name, host, zone string) setHostTestCase {
	return setHostTestCase{
		name:     name,
		host:     host,
		zone:     zone,
		addr:     "",
		rejected: true,
	}
}

func setHostTestCases() []setHostTestCase {
	return S(
		// The zone given goes on the address, as written.
		newSetHostTestCase("IPv6", "::1", "", "::1"),
		newSetHostTestCase("IPv6 zone", "fe80::1", "ETH0", "fe80::1%ETH0"),
		newSetHostTestCase("full-width IPv6 zone", "fe80::１", "ETH0", "fe80::1%ETH0"),

		// A host whose address carries a zone of its own is rejected,
		// whatever the mapping read it from, and whether or not a zone
		// is given.
		newSetHostTestCaseRejected("zone in the host", "fe80::1%eth0", ""),
		newSetHostTestCaseRejected("full-width percent zone in the host", "fe80::1％eth0", ""),
		newSetHostTestCaseRejected("small percent zone in the host", "fe80::1﹪eth0", ""),
		newSetHostTestCaseRejected("zone in the host and a zone", "fe80::1％a", "b"),
	)
}

func TestSetHost(t *testing.T) {
	RunTestCases(t, setHostTestCases())
}

type splitLastRuneTestCase struct {
	name   string
	s      string
	before string
	after  string
	r      rune
	found  bool
}

func (tc splitLastRuneTestCase) Name() string {
	return tc.name
}

func (tc splitLastRuneTestCase) Test(t *testing.T) {
	before, after, found := splitLastRune(tc.r, tc.s)

	AssertEqual(t, tc.before, before, "before")
	AssertEqual(t, tc.after, after, "after")
	AssertEqual(t, tc.found, found, "found")
}

// newSplitLastRuneTestCase declares a string holding r, by what comes
// before and after its last occurrence.
func newSplitLastRuneTestCase(name, s string, r rune, before, after string) splitLastRuneTestCase {
	return splitLastRuneTestCase{
		name:   name,
		s:      MustNotZeroForTest(s),
		before: before,
		after:  after,
		r:      r,
		found:  true,
	}
}

// newSplitLastRuneTestCaseNotFound declares a string not holding r,
// returned whole as what comes before.
func newSplitLastRuneTestCaseNotFound(name, s string, r rune) splitLastRuneTestCase {
	return splitLastRuneTestCase{
		name:   name,
		s:      s,
		before: s,
		after:  "",
		r:      r,
		found:  false,
	}
}

func splitLastRuneTestCases() []splitLastRuneTestCase {
	return S(
		// The string splits at the last r, which neither part keeps.
		newSplitLastRuneTestCase("ASCII", "a:b:c", ':', "a:b", "c"),
		newSplitLastRuneTestCase("ASCII at the end", "a:", ':', "a", ""),
		newSplitLastRuneTestCase("full-width", "a：b：c", '：', "a：b", "c"),
		// An invalid byte reads as utf8.RuneError, one byte wide.
		newSplitLastRuneTestCase("invalid byte", "a\xff"+"b", utf8.RuneError, "a", "b"),

		// Without r, the string comes back whole.
		newSplitLastRuneTestCaseNotFound("absent", "ab", ':'),
		newSplitLastRuneTestCaseNotFound("empty", "", ':'),
	)
}

func TestSplitLastRune(t *testing.T) {
	RunTestCases(t, splitLastRuneTestCases())
}
