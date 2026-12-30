package authn

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"

	"auth-svc/config"
	"auth-svc/internal/directory"
	"auth-svc/pkg/log"

	"github.com/go-ldap/ldap/v3"
)

type LDAPAuthenticator struct {
	config      *config.Config
	logger      log.Logger
	userService *directory.Service
	pool        chan *ldap.Conn
}

var _ Authenticator = (*LDAPAuthenticator)(nil)

func NewLDAPAuthenticator(
	config *config.Config,
	logger log.Logger,
	userRepo *directory.Service,
) *LDAPAuthenticator {
	return &LDAPAuthenticator{
		config:      config,
		logger:      logger,
		userService: userRepo,
		pool:        make(chan *ldap.Conn, config.LDAP.GetMaxIdleConns()),
	}
}

func (l *LDAPAuthenticator) Close(ctx context.Context) error {
	close(l.pool)
	for conn := range l.pool {
		if err := conn.Close(); err != nil {
			return err
		}
	}
	return nil
}

func (l *LDAPAuthenticator) dial() (*ldap.Conn, error) {
	dialer := &net.Dialer{Timeout: time.Duration(l.config.LDAP.TimeoutSeconds) * time.Second}
	tlsconfig := &tls.Config{InsecureSkipVerify: l.config.LDAP.InsecureSkipVerify}
	conn, err := ldap.DialURL(l.config.LDAP.URL, ldap.DialWithDialer(dialer), ldap.DialWithTLSConfig(tlsconfig))
	if err != nil {
		return nil, err
	}

	conn.SetTimeout(time.Duration(l.config.LDAP.TimeoutSeconds))
	if l.config.LDAP.StartTLS {
		if err := conn.StartTLS(tlsconfig); err != nil {
			conn.Close()
			return nil, err
		}
	}

	return conn, nil
}

func (l *LDAPAuthenticator) getConn() (*ldap.Conn, error) {
	for {
		select {
		case conn := <-l.pool:
			if conn == nil || conn.IsClosing() {
				if conn != nil {
					conn.Close()
				}
				continue
			}
			if err := conn.Bind(l.config.LDAP.BindDN, l.config.LDAP.BindPassword); err != nil {
				conn.Close()
				continue
			}
			return conn, nil
		default:
			conn, err := l.dial()
			if err != nil {
				return nil, err
			}
			if err := conn.Bind(l.config.LDAP.BindDN, l.config.LDAP.BindPassword); err != nil {
				return nil, err
			}
			return conn, nil
		}
	}
}

func (l *LDAPAuthenticator) putConn(conn *ldap.Conn) {
	if conn == nil || conn.IsClosing() {
		return
	}

	select {
	case l.pool <- conn:
	default:
		conn.Close()
	}
}

func (l *LDAPAuthenticator) Authenticate(ctx context.Context, username, password string) (*Identity, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	// Get connection from the pool
	conn, err := l.getConn()
	if err != nil {
		return nil, err
	}

	// Prepare to put back conn
	var isConnBroken bool
	defer func() {
		if isConnBroken {
			conn.Close()
			return
		}
		l.putConn(conn)
	}()

	// Search for the user in LDAP
	filter := fmt.Sprintf(l.config.LDAP.UserFilter, ldap.EscapeFilter(username))
	searchReq := ldap.NewSearchRequest(
		l.config.LDAP.BaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		1,
		l.config.LDAP.TimeoutSeconds,
		false,
		filter,
		[]string{"dn", "mail", "cn", "department", "displayName"},
		nil,
	)
	sr, err := conn.Search(searchReq)
	if err != nil {
		isConnBroken = true
		return nil, err
	}
	if len(sr.Entries) == 0 {
		return nil, ErrInvalidCredentials
	}

	// Check user's password by binding with the user's DN
	entry := sr.Entries[0]
	userDN := entry.DN
	if err = conn.Bind(userDN, password); err != nil {
		if ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
			return nil, ErrInvalidCredentials
		}
		if ldap.IsErrorWithCode(err, ldap.ErrorNetwork) {
			isConnBroken = true
		}
		return nil, err
	}

	// Check if the user exists in the local database
	var user *directory.User
	user, err = l.userService.GetUserByUsername(ctx, username)
	if err != nil {
		inp := directory.CreateUserInput{
			Email:          entry.GetAttributeValue("mail"),
			Username:       username,
			FullName:       entry.GetAttributeValue("displayName"),
			Password:       DefaultPassword,
			Status:         directory.UserStatusActive,
			MustChangePass: true,
		}
		user, err = l.userService.CreateUser(ctx, inp)
		if err != nil {
			return nil, err
		}
	}

	return &Identity{
		ID:       user.ID,
		Username: username,
		Email:    user.Email,
	}, nil
}
