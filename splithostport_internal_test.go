package core

import (
	"net"
	"testing"
	"unicode/utf8"
)

// Compile-time verification that test case types implement TestCase interface
var (
	_ TestCase = isNumericLabelTestCase{}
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
