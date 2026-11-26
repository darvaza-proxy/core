package core

import "strings"

// parseHostPort reads the syntax of a host and port, and returns the
// host and the port, brackets removed. It refuses broken syntax, and
// leaves what the host and the port hold unchecked. On failure it
// returns the error alone.
func parseHostPort(hostPort string) (host, port string, err error) {
	var ok bool

	switch {
	case hostPort == "":
		// empty
		err = addrErr(hostPort, "empty address")
		return host, port, err
	case hostPort[0] == '[':
		// [host]:port [host]
		return parseHostPortBracketed(hostPort)
	case strings.Count(hostPort, ":") > 1:
		// IPv6 without brackets
		return hostPort, "", nil
	default:
		// at most one ':', split below
	}

	host, port, ok = splitLastRune(':', hostPort)
	switch {
	case !ok:
		// host without port, as split
	case port == "":
		// host:
		host, err = "", addrErr(hostPort, "missing port after ':'")
	case host == "":
		// :port, no host
	default:
		// host:port, as split
	}

	return host, port, err
}

// parseHostPortBracketed reads a host in brackets, which runs to the
// last ']', and an optional ':' and port after it, and returns the host
// without its brackets. On failure it returns the error alone.
func parseHostPortBracketed(hostPort string) (host, port string, err error) {
	host, s, ok := splitLastRune(']', hostPort[1:])
	switch {
	case !ok:
		// [host
		host, err = "", addrErr(hostPort, "missing ']' in address")
	case host == "":
		// []...
		err = addrErr(hostPort, "missing address in brackets")
	case s == "":
		// [host]
	case s[0] == ':':
		// [host]:...
		port = s[1:]
		if port == "" {
			// [host]:
			host, err = "", addrErr(hostPort, "missing port after ':'")
		}
	default:
		// [host]...
		host, err = "", addrErr(hostPort, "invalid character after ']'")
	}

	return host, port, err
}

// parseHost reads a host without a port through parseHostPort, and
// returns it. It reports false, with no host, for brackets, broken
// syntax and a port.
func parseHost(s string) (host string, ok bool) {
	if strings.HasPrefix(s, "[") {
		// [host] [host]:port
		return "", false
	}

	host, port, err := parseHostPort(s)
	switch {
	case err != nil:
		// "" host:
		return "", false
	case port != "":
		// host:port :port
		return "", false
	default:
		// host
		return host, true
	}
}
