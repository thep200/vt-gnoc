package org

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"auth-svc/config"

	"github.com/go-ldap/ldap/v3"
)

const pageSize = 500

// Source reads the whole organisation.
type Source interface {
	Read(ctx context.Context) (Entries, error)
}

type LDAPSource struct {
	cfg config.LDAP
}

var _ Source = (*LDAPSource)(nil)

func NewLDAPSource(cfg config.LDAP) *LDAPSource { return &LDAPSource{cfg: cfg} }

func (s *LDAPSource) Read(_ context.Context) (Entries, error) {
	timeout := time.Duration(s.cfg.TimeoutSeconds) * time.Second
	tlsConfig := &tls.Config{InsecureSkipVerify: s.cfg.InsecureSkipVerify}
	conn, err := ldap.DialURL(s.cfg.URL,
		ldap.DialWithDialer(&net.Dialer{Timeout: timeout}), ldap.DialWithTLSConfig(tlsConfig))
	if err != nil {
		return Entries{}, fmt.Errorf("dial ldap: %w", err)
	}
	defer conn.Close()
	conn.SetTimeout(timeout)
	if s.cfg.StartTLS {
		if err := conn.StartTLS(tlsConfig); err != nil {
			return Entries{}, fmt.Errorf("start tls: %w", err)
		}
	}
	if err := conn.Bind(s.cfg.BindDN, s.cfg.BindPassword); err != nil {
		return Entries{}, fmt.Errorf("bind ldap: %w", err)
	}

	sync := s.cfg.OrgSync
	units, err := s.search(conn, sync.UnitFilter, "ou", "name", sync.IDAttribute)
	if err != nil {
		return Entries{}, fmt.Errorf("search units: %w", err)
	}
	people, err := s.search(conn, fmt.Sprintf(s.cfg.UserFilter, "*"),
		s.cfg.UsernameAttribute, "displayName", "cn", "mail", sync.TitleAttribute)
	if err != nil {
		return Entries{}, fmt.Errorf("search people: %w", err)
	}

	var out Entries
	for _, e := range units {
		id := e.DN
		// Binary ids (AD objectGUID) are not valid text.
		if raw := e.GetRawAttributeValue(sync.IDAttribute); len(raw) > 0 {
			if id = string(raw); !isPrintable(raw) {
				id = fmt.Sprintf("%x", raw)
			}
		}
		out.Units = append(out.Units, UnitEntry{DN: e.DN, ExternalID: id, Name: first(e, "ou", "name")})
	}
	for _, e := range people {
		out.People = append(out.People, PersonEntry{
			DN:       e.DN,
			Username: e.GetAttributeValue(s.cfg.UsernameAttribute),
			FullName: first(e, "displayName", "cn"),
			Email:    e.GetAttributeValue("mail"),
			Title:    e.GetAttributeValue(sync.TitleAttribute),
		})
	}
	return out, nil
}

func (s *LDAPSource) search(conn *ldap.Conn, filter string, attributes ...string) ([]*ldap.Entry, error) {
	res, err := conn.SearchWithPaging(ldap.NewSearchRequest(
		s.cfg.BaseDN, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false, filter, attributes, nil,
	), pageSize)
	if err != nil {
		return nil, err
	}
	return res.Entries, nil
}

func first(e *ldap.Entry, attributes ...string) string {
	for _, a := range attributes {
		if v := e.GetAttributeValue(a); v != "" {
			return v
		}
	}
	return ""
}

func isPrintable(b []byte) bool {
	for _, c := range b {
		if c < 0x20 || c > 0x7e {
			return false
		}
	}
	return true
}
