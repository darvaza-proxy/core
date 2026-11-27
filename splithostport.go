package core

import (
	"net"
	"net/netip"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

const hostLabelChars = "abcdefghijklmnopqrstuvwxyz0123456789_-"

// MakeHostPort turns a configured address into one to advertise,
// filling in the default port when the input names none. The other side
// splits it with SplitHostPort. The host comes back cleaned, an IPv6
// address bracketed when a port follows it, and the port in canonical
// decimal form. An IPv6 address loses its zone, which names an interface
// of this host. Port 0 in the input, in any spelling, leaves the port
// to be picked when a listener binds, a value MakeHostPort has no way
// to fill, so the input is refused, and the error names it as given.
//
// Examples:
//   - MakeHostPort("localhost", 8080) → "localhost:8080"
//   - MakeHostPort("localhost:9000", 8080) → "localhost:9000"
//   - MakeHostPort("192.168.1.1", 80) → "192.168.1.1:80"
//   - MakeHostPort("::1", 443) → "[::1]:443"
//   - MakeHostPort("[fe80::1%eth0]:443", 0) → "[fe80::1]:443"
//   - MakeHostPort("example.com", 0) → "example.com"
//   - MakeHostPort("example.com:0080", 0) → "example.com:80"
//   - MakeHostPort("example.com:0", 80) → error (port 0 invalid)
//   - MakeHostPort("example.com:00", 80) → error (port 0 invalid)
func MakeHostPort(hostPort string, defaultPort uint16) (string, error) {
	hp, err := checkMakeHostPort(hostPort, defaultPort)
	if err != nil {
		// bad input
		return "", err
	}

	return hp.String(), nil
}

// JoinHostPort is like the standard net.JoinHostPort, but
// it validates the host name and port, and returns it portless
// if the port argument is empty. SplitHostPort splits the result
// back into its host and port.
//
// Unlike net.JoinHostPort, this function:
//   - Validates the host and returns it cleaned: an IP in its
//     canonical text, and a name in Unicode, case-folded as UTS 46
//     maps it, whose ASCII form is an RFC 1123 host name, '_' allowed,
//     within the lengths of RFC 1035. A name the mapping turns into an
//     IP address comes back as that address, and any other name whose
//     last label is a number is refused
//   - Joins the zone of an IPv6 address as written, case included, after
//     a '%', whether the host separates it with a '%', or with a '％' or
//     '﹪', which UTS 46 maps into a '%'. A zone holding a bracket, a
//     ':' or a '：', '﹕' or '︓', a zone separator or NUL is refused
//   - Validates the port is in range 0-65535 and joins it in
//     canonical decimal form
//   - Returns host without port if port is empty
//   - Returns ":port" if host is empty and port is not
//   - Properly handles IPv6 addresses with bracketing
//   - Supports international domain names
//   - Returns descriptive errors for invalid inputs
//
// Examples:
//   - JoinHostPort("localhost", "8080") → "localhost:8080"
//   - JoinHostPort("localhost", "") → "localhost"
//   - JoinHostPort("192.168.1.1", "80") → "192.168.1.1:80"
//   - JoinHostPort("::1", "443") → "[::1]:443"
//   - JoinHostPort("::1", "") → "::1"
//   - JoinHostPort("fe80::1%ETH0", "80") → "[fe80::1%ETH0]:80"
//   - JoinHostPort("example.com", "0080") → "example.com:80"
//   - JoinHostPort("example.com", "0") → "example.com:0" (port 0 allowed)
//   - JoinHostPort("", "8080") → ":8080"
//   - JoinHostPort("invalid host", "80") → error
//   - JoinHostPort("example.com", "99999") → error (port out of range)
func JoinHostPort(host, port string) (string, error) {
	hp, err := checkJoinHostPort(host, port)
	if err != nil {
		// refused
		return "", err
	}

	return hp.String(), nil
}

// SplitHostPort is like net.SplitHostPort but doesn't fail if the
// port isn't part of the string and it validates it if present.
// SplitHostPort will also validate the host is a valid IP or name.
//
// Unlike net.SplitHostPort, this function:
//   - Accepts host:port strings without port (returns empty port)
//   - Accepts a port alone, ":port" (returns empty host)
//   - Validates the host is a valid IP address or hostname, and returns
//     it cleaned: an IP in its canonical text, and a name in Unicode,
//     case-folded as UTS 46 maps it, whose ASCII form is an RFC 1123
//     host name, '_' allowed, within the lengths of RFC 1035. A name
//     the mapping turns into an IP address comes back as that address,
//     and any other name whose last label is a number is refused
//   - Takes a ':', or a '：', '﹕' or '︓', which UTS 46 maps into one,
//     as a colon, which separates a port. An input without brackets
//     holding two colons or more is an IPv6 address without a port, so
//     a port after an IPv6 address needs the brackets
//   - Returns the zone of an IPv6 address as written, case included,
//     after a '%', whether the input separates it with a '%', or with a
//     '％' or '﹪', which UTS 46 maps into a '%'. A zone holding a
//     bracket, a colon, a zone separator or NUL is refused
//   - Validates the port is in range 0-65535 and returns it in
//     canonical decimal form
//   - Supports international domain names with punycode conversion
//   - Returns descriptive errors for invalid inputs
//
// Examples:
//   - SplitHostPort("localhost:8080") → ("localhost", "8080", nil)
//   - SplitHostPort("localhost:0080") → ("localhost", "80", nil)
//   - SplitHostPort("localhost") → ("localhost", "", nil)
//   - SplitHostPort("192.168.1.1:80") → ("192.168.1.1", "80", nil)
//   - SplitHostPort("[::1]:443") → ("::1", "443", nil)
//   - SplitHostPort("::1") → ("::1", "", nil)
//   - SplitHostPort("[fe80::1%ETH0]:80") → ("fe80::1%ETH0", "80", nil)
//   - SplitHostPort("example.com") → ("example.com", "", nil)
//   - SplitHostPort("Hello.世界") → ("hello.世界", "", nil)
//   - SplitHostPort(":8080") → ("", "8080", nil)
//   - SplitHostPort("invalid host") → error
//   - SplitHostPort("example.com:99999") → error (port out of range)
func SplitHostPort(hostPort string) (host, port string, err error) {
	hp, err := checkHostPort(hostPort)
	if err != nil {
		// refused
		return "", "", err
	}

	_, host = hp.Host()
	port, _ = hp.Port()
	return host, port, nil
}

// SplitHostPortASCII splits and validates as SplitHostPort does, and
// returns a name in its ASCII form, a label outside ASCII in punycode.
// An IP address comes back in its canonical text, as from SplitHostPort.
//
// Examples:
//   - SplitHostPortASCII("Hello.世界:443") → ("hello.xn--rhqv96g", "443", nil)
//   - SplitHostPortASCII("example.com") → ("example.com", "", nil)
//   - SplitHostPortASCII("[::1]:443") → ("::1", "443", nil)
//   - SplitHostPortASCII("invalid host") → error
func SplitHostPortASCII(hostPort string) (host, port string, err error) {
	hp, err := checkHostPort(hostPort)
	if err != nil {
		// refused
		return "", "", err
	}

	host, _ = hp.Host()
	port, _ = hp.Port()
	return host, port, nil
}

// SplitAddrPortASCII splits and validates as SplitHostPort does, and
// returns the host in ASCII, and as an IP address where it is one. A
// host that is an IP address, or that UTS 46 maps into one, comes back
// as addr, as ParseAddr reads it, and as host in addr's text. Any other
// host is a name, and comes back as host in its ASCII form, a label
// outside ASCII in punycode, with the zero netip.Addr. A port alone
// comes back with neither. The port is in canonical decimal form, or
// empty where the input carries none.
//
// Examples:
//   - SplitAddrPortASCII("[::1]:443") → (::1, "::1", "443", nil)
//   - SplitAddrPortASCII("192.168.1.1") → (192.168.1.1, "192.168.1.1", "", nil)
//   - SplitAddrPortASCII("Hello.世界:443") → (netip.Addr{}, "hello.xn--rhqv96g", "443", nil)
//   - SplitAddrPortASCII(":8080") → (netip.Addr{}, "", "8080", nil)
//   - SplitAddrPortASCII("invalid host") → error
//
//revive:disable-next-line:function-result-limit // the address and the host, beside the port
func SplitAddrPortASCII(addrPort string) (addr netip.Addr, host, port string, err error) {
	hp, err := checkHostPort(addrPort)
	if err != nil {
		// refused
		return netip.Addr{}, "", "", err
	}

	addr, _ = hp.Addr()
	host, _ = hp.Host()
	port, _ = hp.Port()
	return addr, host, port, nil
}

// SplitAddrPort splits a string containing an IP address and an optional port,
// and validates it. Returns the address as netip.Addr and port as uint16.
//
// This function:
//   - Accepts IP addresses with optional port numbers
//   - Validates the address is a valid IPv4 or IPv6 address, or a host
//     UTS 46 maps into one, which comes back as that address
//   - Returns the zone of an IPv6 address as SplitHostPort does
//   - Validates the port is in range 0-65535; the port is 0 when the
//     string carries none, as it is when the string says 0
//   - Accepts a port alone, returning the zero netip.Addr with it
//   - Properly handles IPv6 addresses with brackets
//   - Returns zero values and error for invalid inputs
//
// Examples:
//   - SplitAddrPort("192.168.1.1:8080") → (192.168.1.1, 8080, nil)
//   - SplitAddrPort("192.168.1.1") → (192.168.1.1, 0, nil)
//   - SplitAddrPort("[::1]:443") → (::1, 443, nil)
//   - SplitAddrPort("::1") → (::1, 0, nil)
//   - SplitAddrPort("127.0.0.1:80") → (127.0.0.1, 80, nil)
//   - SplitAddrPort(":8080") → (netip.Addr{}, 8080, nil)
//   - SplitAddrPort("invalid") → error
//   - SplitAddrPort("192.168.1.1:99999") → error (port out of range)
func SplitAddrPort(addrPort string) (addr netip.Addr, port uint16, err error) {
	hp, err := checkHostPort(addrPort)
	if err != nil {
		// refused
		return netip.Addr{}, 0, err
	}

	addr, ok := hp.Addr()
	switch {
	case ok:
		// IP address
	case hp.IsName():
		// name, not an address
		return netip.Addr{}, 0, addrErr(addrPort, "invalid address")
	default:
		// port alone
	}

	port, _ = hp.PortNumber()
	return addr, port, nil
}

// hostPortParts is a host and port as setHost and setPort fill them in.
type hostPortParts struct {
	addr       netip.Addr // IP address with its zone, or the zero netip.Addr
	host       string     // host as written, without its brackets and zone
	ascii      string     // name in ASCII, empty for an IP address
	unicode    string     // name in Unicode, empty for an IP address
	port       string     // port in canonical decimal form, empty for none
	portNumber uint16     // port as a number, 0 for none
}

// IsName reports whether the host is a name rather than an IP address.
func (p *hostPortParts) IsName() bool {
	return !p.addr.IsValid() && p.host != ""
}

// Host returns the host in ASCII and in Unicode: an IP address's
// canonical text as both, a name's two forms, or nothing for a port
// alone.
func (p *hostPortParts) Host() (ascii, unicode string) {
	if p.addr.IsValid() {
		// IP address, in its canonical text
		s := p.addr.String()
		return s, s
	}

	// name, or nothing for a port alone
	return p.ascii, p.unicode
}

// Addr returns the IP address and true, or the zero netip.Addr and
// false for a name or a port alone.
func (p *hostPortParts) Addr() (netip.Addr, bool) {
	return p.addr, p.addr.IsValid()
}

// Port returns the port in canonical decimal form and true, or nothing
// and false where the parts hold none.
func (p *hostPortParts) Port() (string, bool) {
	return p.port, p.port != ""
}

// PortNumber returns the port as a number and true, or 0 and false
// where the parts hold none.
func (p *hostPortParts) PortNumber() (uint16, bool) {
	return p.portNumber, p.port != ""
}

// String returns the host joined to the port, either possibly empty: an
// IP address in its canonical text, through netip.AddrPort where a port
// follows, and a name in Unicode.
func (p *hostPortParts) String() string {
	switch {
	case !p.addr.IsValid():
		if p.port == "" {
			// name alone
			return p.unicode
		}

		// name and port, or a port alone
		return p.unicode + ":" + p.port
	case p.port == "":
		// IP address alone
		return p.addr.String()
	default:
		// IP address and port
		return netip.AddrPortFrom(p.addr, p.portNumber).String()
	}
}

// setHost checks a host and its zone through mapValidHostForms, and
// fills in the host as written, with the address, the zone put on it,
// where it is an IP address, or a host UTS 46 maps into one, and with
// the forms mapValidHostForms returns where it is a name. It reports
// false for a host or zone mapValidHostForms refuses, an empty host
// among them, and for a host whose address carries a zone of its own,
// and leaves the parts as they were.
func (p *hostPortParts) setHost(host, zone string) bool {
	addr, ascii, unicode, ok := mapValidHostForms(host, zone)
	switch {
	case !ok:
		// bad host or zone
		return false
	case addr.Zone() != "":
		// an address carrying a zone of its own
		return false
	case zone != "":
		// IPv6 address, the zone put on it
		addr = addr.WithZone(zone)
	default:
		// no zone given, the address as mapValidHostForms returns it
	}

	p.addr, p.host, p.ascii, p.unicode = addr, host, ascii, unicode
	return true
}

// setPort checks a port through canonicalPort, and fills it in, in
// canonical decimal form and as a number. It reports false for a port
// canonicalPort refuses, an empty one among them, and leaves the parts
// as they were.
func (p *hostPortParts) setPort(port string) bool {
	s, n, ok := canonicalPort(port)
	if !ok {
		// bad port
		return false
	}

	p.port, p.portNumber = s, n
	return true
}

// setPortNumber fills in a port read as the number n, in canonical
// decimal form, as canonicalPortText writes it, and as the number.
func (p *hostPortParts) setPortNumber(port string, n uint16) {
	p.port, p.portNumber = canonicalPortText(port, n), n
}

// fillPort fills in a port given as a number, in canonical decimal form
// and as the number, where the parts hold no port. It leaves the parts
// as they were for 0, and where a port is already filled in.
func (p *hostPortParts) fillPort(n uint16) {
	if p.port == "" && n != 0 {
		p.port, p.portNumber = formatPort(n), n
	}
}

// clearZone removes the zone from the address, where it has one.
func (p *hostPortParts) clearZone() {
	p.addr = p.addr.WithZone("")
}

// setHostPort reads a host, its zone and a port through parseHostPort,
// and fills them in through setHost and setPortNumber, the host first,
// skipping either where the input carries none. A refused input comes
// back as an error naming it, and the parts are then to be thrown away.
func (p *hostPortParts) setHostPort(hostPort string) error {
	// a failed parse leaves text empty
	var text hostPortText
	err := parseHostPort(&text, hostPort)
	switch {
	case err != nil:
		// bad syntax
		return err
	case text.host != "" && !p.setHost(text.host, text.zone):
		// bad host or zone
		return addrErr(hostPort, "invalid address")
	case text.port == "":
		// host checked, possibly empty, and no port
		return nil
	case !text.validPort:
		// bad port
		return addrErr(hostPort, "invalid port")
	default:
		// host and port checked, the host possibly empty
		p.setPortNumber(text.port, text.portNumber)
		return nil
	}
}

// checkHostPort returns a host and port as setHostPort fills them in. A
// refused input comes back as the zero hostPortParts and an error naming
// it.
func checkHostPort(hostPort string) (hp hostPortParts, err error) {
	err = hp.setHostPort(hostPort)
	if err != nil {
		// refused
		return hostPortParts{}, err
	}

	return hp, nil
}

// checkJoinHostPort returns a host and port as setHost and setPort fill
// them in, skipping the host where it is empty and a port follows, and
// the port where it is empty. The host is read, and split from its
// zone, through parseHost first. A refused host or port comes back as
// the zero hostPortParts and an error naming it alone, a port as
// ":port".
func checkJoinHostPort(host, port string) (hp hostPortParts, err error) {
	switch {
	case host != "":
		s, zone, ok := parseHost(host)
		if !ok || !hp.setHost(s, zone) {
			// bad host or zone
			return hostPortParts{}, addrErr(host, "invalid host")
		}
	case port == "":
		// empty host and port
		return hostPortParts{}, addrErr(host, "invalid host")
	default:
		// port alone
	}

	if port != "" && !hp.setPort(port) {
		// bad port
		return hostPortParts{}, addrErr(":"+port, "invalid port")
	}

	return hp, nil
}

// checkMakeHostPort returns a host and port as setHostPort fills them
// in, with defaultPort filled in through fillPort, and the address
// without its zone. Port 0 in the input and any input setHostPort
// refuses come back as the zero hostPortParts and an error naming the
// input.
func checkMakeHostPort(hostPort string, defaultPort uint16) (hp hostPortParts, err error) {
	err = hp.setHostPort(hostPort)
	switch {
	case err != nil:
		// refused
		return hostPortParts{}, err
	case hp.port == "0":
		// port 0 in any spelling, written canonical by setPort
		return hostPortParts{}, addrErr(hostPort, "invalid port")
	default:
		// port checked, or none
		hp.fillPort(defaultPort)
	}

	// a zone names an interface of this host, nothing the other side
	// can use
	hp.clearZone()
	return hp, nil
}

func splitLastRune(r rune, s string) (before, after string, found bool) {
	i := strings.LastIndexFunc(s, func(v rune) bool {
		return r == v
	})
	if i < 0 {
		return s, "", false
	}
	_, size := utf8.DecodeRuneInString(s[i:])
	return s[:i], s[i+size:], true
}

func parsePort(s string) (uint16, error) {
	u64, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, err
	}
	return uint16(u64), nil
}

func formatPort(n uint16) string {
	return strconv.FormatUint(uint64(n), 10)
}

// canonicalPort validates a port string and returns it in canonical
// decimal form, and as a number. The text comes back as given, or
// written again where it starts with a '0' and is longer than one
// digit, so a spelling such as "0080" comes back as "80".
func canonicalPort(s string) (string, uint16, bool) {
	n, err := parsePort(s)
	if err != nil {
		// bad port
		return "", 0, false
	}
	return canonicalPortText(s, n), n, true
}

// canonicalPortText returns the text of a port read as the number n in
// canonical decimal form: as given, or written again where it starts
// with a '0' and is longer than one digit.
func canonicalPortText(s string, n uint16) string {
	if len(s) > 1 && s[0] == '0' {
		// leading zeros
		return formatPort(n)
	}
	// canonical as given
	return s
}

// mapValidHostForms maps a host as mapHost does, and validates it as an
// IP address or a name, and a zone after it as zoneMayFollow reports.
// Where the host is an IP address, or UTS 46 maps it into one, it
// returns the address as ParseAddr reads it, in the host or in what
// the mapping gives, a zone included, and no text; the zone given is
// not put on it. A name comes back with the zero netip.Addr, in the
// forms validNameForms returns. A host it refuses, or a zone after an
// IPv4 address or a name, comes back as nothing but false.
//
//revive:disable-next-line:function-result-limit // the host in its forms
func mapValidHostForms(s, zone string) (addr netip.Addr, ascii, unicode string, ok bool) {
	addr, ascii, ok = mapHost(s)
	switch {
	case !ok:
		// refused by idna, nothing to return
	case addr.IsValid() && !zoneMayFollow(addr, zone):
		// a zone after an IPv4 address
		addr, ok = netip.Addr{}, false
	case addr.IsValid():
		// IP address, without the zone given, no text
	case zone != "":
		// a zone after a name
		ascii, ok = "", false
	default:
		// name
		ascii, unicode, ok = validNameForms(ascii)
	}

	return addr, ascii, unicode, ok
}

// zoneMayFollow reports whether a zone may follow an IP address: none,
// or one after an IPv6 address.
func zoneMayFollow(addr netip.Addr, zone string) bool {
	return zone == "" || addr.Is6()
}

// validNameForms validates a name, given in the ASCII form UTS 46 maps
// it into, as a host name, and returns it in that form and in Unicode.
// It decodes a name with a label in punycode, as hasALabel reports,
// and returns any other as it is in both. A name it refuses comes back
// as nothing but false.
func validNameForms(name string) (ascii, unicode string, ok bool) {
	switch {
	case !validHostName(name):
		// not a host name
		return "", "", false
	case !hasALabel(name):
		// name in plain ASCII, its own Unicode form
		return name, name, true
	default:
		// international name
		var err error
		unicode, err = nameProfile.ToUnicode(name)
		if err != nil {
			// idna refuses, once decoded, some names ToASCII
			// accepts, the bidi rule among others
			return "", "", false
		}
		return name, unicode, true
	}
}

// mapHost reads a host as an IP address, or maps it through UTS 46 and
// reads the result as one. It returns the address where either is one,
// and otherwise the ASCII form of the name, not yet checked by
// validHostName. It reports false where idna refuses the host.
func mapHost(s string) (netip.Addr, string, bool) {
	if addr, err := ParseAddr(s); err == nil {
		// IP address
		return addr, "", true
	}

	ascii, err := nameProfile.ToASCII(s)
	switch {
	case err != nil:
		// refused by idna
		return netip.Addr{}, "", false
	case ascii != s:
		// mapped, maybe into an IP address
		if addr, err := ParseAddr(ascii); err == nil {
			return addr, "", true
		}
	default:
		// unchanged, and already read as no IP address
	}

	// name
	return netip.Addr{}, ascii, true
}

// nameProfile maps a name through UTS 46 for lookup, with the STD3 and
// hyphen checks off, as validHostName checks characters and hyphens
// instead.
var nameProfile = idna.New(
	idna.MapForLookup(),
	idna.BidiRule(),
	idna.StrictDomainName(false),
	idna.CheckHyphens(false),
)

// validHostName reports whether an ASCII name is a host name: at most
// 253 octets, as RFC 1035 allows, labels validHostLabel accepts, and a
// last label that is not a number, as no top-level domain is.
func validHostName(s string) bool {
	if len(s) > 253 {
		// too long
		return false
	}

	for label := range strings.SplitSeq(s, ".") {
		if !validHostLabel(label) {
			// bad label
			return false
		}
	}
	return !isNumericLabel(lastLabel(s))
}

// validHostLabel reports whether an ASCII label is an RFC 1123 host name
// label, '_' allowed: 1 to 63 octets of lower-case letters, digits, '_'
// and '-', neither starting nor ending with '-', nor decoding, as an
// A-label, into a label that does.
func validHostLabel(s string) bool {
	switch {
	case s == "", len(s) > 63:
		// empty, or too long
		return false
	case s[0] == '-', s[len(s)-1] == '-':
		// hyphen at an end
		return false
	case strings.Trim(s, hostLabelChars) != "":
		// bad character
		return false
	default:
		return validALabelHyphens(s)
	}
}

// hasALabel reports whether an ASCII name has a label in punycode, an
// A-label, one starting "xn--".
func hasALabel(s string) bool {
	return strings.HasPrefix(s, "xn--") || strings.Contains(s, ".xn--")
}

// validALabelHyphens reports whether a label starting "xn--" decodes
// into one neither starting nor ending with '-', which its ASCII form
// does not show. It decodes only an A-label whose ASCII characters,
// those before its last '-', start or end with one. Any other label
// passes.
func validALabelHyphens(s string) bool {
	enc, ok := strings.CutPrefix(s, "xn--")
	if !ok {
		// not an A-label
		return true
	}

	basic, _, _ := splitLastRune('-', enc)
	if !strings.HasPrefix(basic, "-") && !strings.HasSuffix(basic, "-") {
		// no hyphen at either end of its ASCII characters
		return true
	}

	// nameProfile.ToASCII has already refused a label that fails to
	// decode
	u := Must(idna.Punycode.ToUnicode(s))
	return !strings.HasPrefix(u, "-") && !strings.HasSuffix(u, "-")
}

// isNumericLabel reports whether a label is a number, one or more
// digits or "0x" followed by hexadecimal digits, as the WHATWG URL
// parser reads the last label of a host.
func isNumericLabel(s string) bool {
	if hex, ok := strings.CutPrefix(s, "0x"); ok {
		return strings.Trim(hex, "0123456789abcdef") == ""
	}
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// lastLabel returns the label after the last dot of a name.
func lastLabel(s string) string {
	return s[strings.LastIndexByte(s, '.')+1:]
}

func addrErr(addr, why string) error {
	return &net.AddrError{Err: why, Addr: addr}
}
