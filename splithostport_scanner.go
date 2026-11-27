package core

import (
	"math"
	"strings"
	"unicode/utf8"
)

// The syntax of a host and port, as scanHostPort reads it, in the
// notation of parsing expression grammars: a choice takes the first of
// its alternatives that matches, '.' is any character, &e and !e look
// ahead for e or for its absence without reading it, and e?, e* and e+
// read e at most once, any number of times and at least once.
//
//	HostPort      <- Bracketed
//	               / &TwoColons PlainIPv6
//	               / !TwoColons Plain
//	Bracketed     <- '[' BracketedHost Zone? ']' (Colon Port)? !.
//	PlainIPv6     <- !'[' IPv6Host Zone? !.
//	Plain         <- !'[' (Host Zone? (Colon Port)? / Colon Port) !.
//	TwoColons     <- (!Colon .)* Colon (!Colon .)* Colon
//	BracketedHost <- (!ZoneSep !']' .)+
//	IPv6Host      <- (!ZoneSep .)+
//	Host          <- (!ZoneSep !Colon .)+
//	Zone          <- ZoneSep ZoneChar+
//	ZoneChar      <- !('[' / ']' / Colon / ZoneSep / '\0') .
//	Port          <- .+
//	ZoneSep       <- '%' / '％' / '﹪'
//	Colon         <- ':' / '：' / '﹕' / '︓'
//
// Outside brackets, an input holding two colons or more is an IPv6
// address without a port, its zone running to the end. ZoneSep and
// Colon list '%' and ':' and the runes UTS 46 maps into exactly '%' or
// exactly ':', each taken as the rune it maps into. What the host and
// the port hold is left to the checks that follow.

// The runes UTS 46 maps into '%', which separate a zone as '%' does.
const (
	fullWidthPercent = '％'
	smallPercent     = '﹪'
)

// The runes UTS 46 maps into ':', which separate a port and count
// towards the two ':' of an IPv6 address without brackets as ':' does.
const (
	fullWidthColon = '：'
	smallColon     = '﹕'
	verticalColon  = '︓'
)

// The reasons scanHostPort refuses an input for, which parseHostPort
// gives an error naming the input.
const (
	errEmptyAddress            StringError = "empty address"
	errMissingBracket          StringError = "missing ']' in address"
	errMissingBracketedAddress StringError = "missing address in brackets"
	errMissingAddress          StringError = "missing address before the separator"
	errMissingZone             StringError = "missing zone after the separator"
	errMissingPort             StringError = "missing port after the colon"
	errCharacterAfterBracket   StringError = "invalid character after ']'"
	errCharacterInZone         StringError = "invalid character in zone"
)

// hostPortText is a host and port as scanHostPort reads them: the host,
// its zone and the port as written, brackets and separators removed,
// and the port's number, where its text is a decimal number within 16
// bits, as validPort reports.
type hostPortText struct {
	host       string
	zone       string
	port       string
	portNumber uint16
	validPort  bool
}

// setPort fills in a port as written, and its number where readPort
// reads one.
func (t *hostPortText) setPort(port string) {
	t.port = port
	t.portNumber, t.validPort = readPort(port)
}

// parseHostPort reads the syntax of a host and port through
// scanHostPort into text. A refused input leaves text as it was, and
// comes back as an error naming it.
func parseHostPort(text *hostPortText, hostPort string) error {
	if err := scanHostPort(text, hostPort); err != nil {
		// refused
		return addrErr(hostPort, err.Error())
	}
	return nil
}

// scanHostPort reads a host and port by the grammar above, and fills in
// text with the host, its zone and the port, brackets and the zone's
// separator removed, so that the zone stays out of the mapping the host
// goes through. It leaves what the host and the port hold unchecked,
// reading the port's number where its text is one. An input the grammar
// does not match leaves text as it was, and comes back as one of the
// reasons above.
func scanHostPort(text *hostPortText, hostPort string) error {
	var m hostPortMarks

	switch {
	case hostPort == "":
		// empty
		return errEmptyAddress
	case hostPort[0] == '[':
		// [host]:port [host]
		markHostPort(&m, hostPort)
		return m.readBracketed(text, hostPort)
	default:
		// host:port host :port
		markHostPort(&m, hostPort)
		return m.readPlain(text, hostPort)
	}
}

// hostPortMarks holds the positions of what separates the pieces of a
// host and port, each the length of the text where there is none.
type hostPortMarks struct {
	end    int // the length of the text
	close  int // the first ']'
	sep    int // the first zone separator
	zone   int // where the zone starts, after the separator at sep
	colon  int // the first colon
	port   int // where a port starts, after the colon at colon
	bad    int // the first '[', ']', colon, zone separator or NUL after sep
	colons int // how many colons the text holds
}

// markHostPort reads a host and port once, rune by rune, left to right,
// and fills in m with the positions of what separates its pieces. A
// colon is a ':' or a rune UTS 46 maps into one.
func markHostPort(m *hostPortMarks, s string) {
	n := len(s)
	closeAt, sep, zone, colon, port, bad, colons := n, n, n, n, n, n, 0
	for i, r := range s {
		switch r {
		case ':', fullWidthColon, smallColon, verticalColon:
			colons++
			colon = min(colon, i)
			port = min(port, i+utf8.RuneLen(r))
		case ']':
			closeAt = min(closeAt, i)
		case '%', fullWidthPercent, smallPercent:
			// the first is the separator, a later one bad
			sep = min(sep, i)
			zone = min(zone, i+utf8.RuneLen(r))
		case '[', 0:
			// bad in a zone
		default:
			// part of a host, a zone or a port
			continue
		}

		if sep < i {
			// in or after the zone
			bad = min(bad, i)
		}
	}

	m.end, m.close, m.sep, m.zone = n, closeAt, sep, zone
	m.colon, m.port, m.bad, m.colons = colon, port, bad, colons
}

// readBracketed reads a host and port marked by markHostPort, starting
// with a '[', into text: the host, which runs to the zone separator or
// the ']', the zone, which runs to the ']', the ']' and a colon and the
// port. On failure it leaves text as it was, and returns the reason.
func (m *hostPortMarks) readBracketed(text *hostPortText, s string) error {
	hasZone := m.sep < m.close
	after := min(m.close+1, m.end) // after the ']', or the end
	portAt := after + colonLen(s[after:])
	hasPort := portAt > after
	if err := m.bracketedError(portAt, hasZone, hasPort); err != nil {
		return err
	}

	text.host = s[1:min(m.sep, m.close)]
	if hasZone {
		// [host%zone]
		text.zone = s[m.zone:m.close]
	}
	if hasPort {
		// [host]:port
		text.setPort(s[portAt:])
	}
	return nil
}

// bracketedError returns the reason readBracketed refuses its input
// for, or nil.
func (m *hostPortMarks) bracketedError(portAt int, hasZone, hasPort bool) error {
	switch {
	case m.close == m.end:
		// [host
		return errMissingBracket
	case min(m.sep, m.close) == 1:
		// []... [%zone]...
		return errMissingBracketedAddress
	case hasPort && portAt == m.end:
		// [host]:
		return errMissingPort
	case !hasPort && m.close+1 < m.end:
		// [host]...
		return errCharacterAfterBracket
	case hasZone:
		// [host%zone]...
		return m.zoneError(m.close)
	default:
		// [host] [host]:port
		return nil
	}
}

// readPlain reads a host and port marked by markHostPort, without
// brackets, into text: the host, which runs to the zone separator or the
// stop, the zone, which runs to the stop, and a colon and the port where
// the stop is a colon. The stop is the text's first colon, or its end
// where it holds more than one, an IPv6 address without brackets. On
// failure it leaves text as it was, and returns the reason.
func (m *hostPortMarks) readPlain(text *hostPortText, s string) error {
	stop := m.colon
	if m.colons > 1 {
		// IPv6 without brackets, its zone running to the end
		stop = m.end
	}

	hasZone := m.sep < stop
	hasPort := stop < m.end
	if err := m.plainError(stop, hasZone, hasPort); err != nil {
		return err
	}

	text.host = s[:min(m.sep, stop)]
	if hasZone {
		// host%zone
		text.zone = s[m.zone:stop]
	}
	if hasPort {
		// host:port, the stop being the first colon
		text.setPort(s[m.port:])
	}
	return nil
}

// plainError returns the reason readPlain refuses its input for, or
// nil.
func (m *hostPortMarks) plainError(stop int, hasZone, hasPort bool) error {
	switch {
	case hasZone && m.sep == 0:
		// %zone
		return errMissingAddress
	case hasPort && m.port == m.end:
		// host:
		return errMissingPort
	case hasZone:
		// host%zone...
		return m.zoneError(stop)
	default:
		// host host:port :port
		return nil
	}
}

// zoneError returns the reason the zone running from after the zone
// separator to stop is refused for, or nil.
func (m *hostPortMarks) zoneError(stop int) error {
	switch {
	case m.zone == stop:
		// host%
		return errMissingZone
	case m.bad < stop:
		// host%a]b host%a[b host%a%b, or host%a:b where the colon is
		// no stop
		return errCharacterInZone
	default:
		// host%zone
		return nil
	}
}

// colonLen returns the length of the colon s starts with, a ':' or a
// rune UTS 46 maps into one, or 0 where it starts with none.
func colonLen(s string) int {
	if s != "" && s[0] == ':' {
		// the ASCII ':'
		return 1
	}
	return colonRuneLen(s)
}

// colonRuneLen returns the length of the rune UTS 46 maps into ':' that
// s starts with, or 0 where it starts with none.
func colonRuneLen(s string) int {
	r, size := utf8.DecodeRuneInString(s)
	switch r {
	case fullWidthColon, smallColon, verticalColon:
		return size
	default:
		return 0
	}
}

// readPort reads a port's text as a decimal number, and returns it and
// whether the text is one within 16 bits: one or more digits, leading
// zeros among them, and nothing else, as canonicalPort reads it.
func readPort(s string) (uint16, bool) {
	var v uint32
	for i := 0; i < len(s); i++ {
		c := s[i] - '0'
		if c > 9 {
			// not a digit
			return 0, false
		}
		if v <= math.MaxUint16 {
			// held past 16 bits, where it no longer grows
			v = v*10 + uint32(c)
		}
	}

	if s == "" || v > math.MaxUint16 {
		// no digits, or past 16 bits
		return 0, false
	}
	return uint16(v), true
}

// parseHost reads a host without a port through scanHostPort, and
// returns it and its zone, the zone's separator removed. It reports
// false, with no host or zone, for brackets, broken syntax, a zone
// scanHostPort refuses and a port.
func parseHost(s string) (host, zone string, ok bool) {
	if strings.HasPrefix(s, "[") {
		// [host] [host]:port
		return "", "", false
	}

	var text hostPortText
	err := scanHostPort(&text, s)
	switch {
	case err != nil:
		// "" host: %zone host% host%a]b
		return "", "", false
	case text.port != "":
		// host:port :port
		return "", "", false
	default:
		// host host%zone
		return text.host, text.zone, true
	}
}
