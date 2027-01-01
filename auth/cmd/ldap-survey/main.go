// Command ldap-survey measures whether a directory can supply the organisation
// tree and unit heads. It only binds and searches, and prints totals only: no
// names, usernames, emails or DNs, so the output can be shared.
//
//	LDAP_URL, LDAP_BIND_DN, LDAP_BIND_PASSWORD, LDAP_BASE_DN  required
//	LDAP_USER_FILTER, LDAP_UNIT_FILTER                        optional, detected otherwise
//	LDAP_START_TLS, LDAP_INSECURE_SKIP_VERIFY, LDAP_ALLOW_PLAINTEXT  optional, "true"
package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
)

const (
	pageSize = 500
	timeout  = 30 * time.Second
	// adCapability is advertised by Active Directory in the root DSE.
	adCapability = "1.2.840.113556.1.4.800"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ldap-survey:", err)
		os.Exit(1)
	}
}

func run() error {
	env := map[string]string{}
	for _, name := range []string{"LDAP_URL", "LDAP_BIND_DN", "LDAP_BIND_PASSWORD", "LDAP_BASE_DN"} {
		if env[name] = os.Getenv(name); env[name] == "" {
			return fmt.Errorf("%s is required", name)
		}
	}
	conn, err := dial(env["LDAP_URL"])
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.Bind(env["LDAP_BIND_DN"], env["LDAP_BIND_PASSWORD"]); err != nil {
		return fmt.Errorf("bind: %w", err)
	}

	s := schemaFor(isActiveDirectory(conn))
	if f := os.Getenv("LDAP_USER_FILTER"); strings.Contains(f, "%s") {
		s.userFilter = strings.ReplaceAll(f, "%s", "*")
	}
	if f := os.Getenv("LDAP_UNIT_FILTER"); f != "" {
		s.unitFilter = f
	}

	units, err := search(conn, env["LDAP_BASE_DN"], s.unitFilter, append([]string{"ou", "name", s.id}, unitAttributes...))
	if err != nil {
		return fmt.Errorf("search units: %w", err)
	}
	people, err := search(conn, env["LDAP_BASE_DN"], s.userFilter,
		slices.Concat([]string{s.username}, personAttributes, statusAttributes))
	if err != nil {
		return fmt.Errorf("search people: %w", err)
	}
	fmt.Print(report(s, units, people))
	return nil
}

func dial(rawURL string) (*ldap.Conn, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, errors.New("LDAP_URL is not a valid URL")
	}
	startTLS := os.Getenv("LDAP_START_TLS") == "true"
	ip := net.ParseIP(u.Hostname())
	loopback := u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	if u.Scheme != "ldaps" && !startTLS && !loopback && os.Getenv("LDAP_ALLOW_PLAINTEXT") != "true" {
		return nil, errors.New("refusing to send the password unencrypted: use ldaps://, LDAP_START_TLS=true or LDAP_ALLOW_PLAINTEXT=true")
	}
	tlsConfig := &tls.Config{
		ServerName:         u.Hostname(),
		InsecureSkipVerify: os.Getenv("LDAP_INSECURE_SKIP_VERIFY") == "true",
	}
	conn, err := ldap.DialURL(rawURL,
		ldap.DialWithDialer(&net.Dialer{Timeout: timeout}), ldap.DialWithTLSConfig(tlsConfig))
	if err != nil {
		return nil, fmt.Errorf("dial: %w", err)
	}
	conn.SetTimeout(timeout)
	if startTLS {
		if err := conn.StartTLS(tlsConfig); err != nil {
			conn.Close()
			return nil, fmt.Errorf("start tls: %w", err)
		}
	}
	return conn, nil
}

func isActiveDirectory(conn *ldap.Conn) bool {
	res, err := conn.Search(ldap.NewSearchRequest("", ldap.ScopeBaseObject, ldap.NeverDerefAliases,
		0, 0, false, "(objectClass=*)", []string{"supportedCapabilities"}, nil))
	return err == nil && len(res.Entries) == 1 &&
		slices.Contains(res.Entries[0].GetAttributeValues("supportedCapabilities"), adCapability)
}

func search(conn *ldap.Conn, base, filter string, attributes []string) ([]*ldap.Entry, error) {
	res, err := conn.SearchWithPaging(ldap.NewSearchRequest(
		base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false, filter, attributes, nil), pageSize)
	if err != nil {
		return nil, err
	}
	return res.Entries, nil
}
