// Package config provide configuration
package config

import (
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	DefaultAccessTTL     = 30 * time.Minute
	DefaultRefreshTTL    = 24 * time.Hour
	DefaultChallengeTTL  = 3 * time.Minute
	DefaultRefreshLength = 32
	DefaultTokenType     = "Bearer"

	LDAPMaxIdleConns = 10
)

type (
	App struct {
		Mode           string `mapstructure:"mode"`
		Name           string `mapstructure:"name"`
		OtlpLoggerAddr string `mapstructure:"otlp_addr"`
		InternalSecret string `mapstructure:"internal_secret"`
	}

	GRPC struct {
		Port        string `mapstructure:"port"`
		Reflectable bool   `mapstructure:"reflectable"`
	}

	HTTP struct {
		Port string `mapstructure:"port"`
	}

	Redis struct {
		Host             string `mapstructure:"host"`
		Port             string `mapstructure:"port"`
		Username         string `mapstructure:"username"`
		Password         string `mapstructure:"password"`
		PoolSize         int    `mapstructure:"pool_size"`
		MinIdleConns     int    `mapstructure:"min_idle_conns"`
		MaxRetries       int    `mapstructure:"max_retries"`
		DialTimeout      int    `mapstructure:"dial_timeout"`
		ReadTimeout      int    `mapstructure:"read_timeout"`
		WriteTimeout     int    `mapstructure:"write_timeout"`
		PoolTimeout      int    `mapstructure:"pool_timeout"`
		SentinelAddrs    string `mapstructure:"sentinel_addrs"`
		SentinelMaster   string `mapstructure:"sentinel_master"`
		SentinelPassword string `mapstructure:"sentinel_password"`
	}

	DBCfg struct {
		Host            string `mapstructure:"host"`
		Port            string `mapstructure:"port"`
		Username        string `mapstructure:"username"`
		Password        string `mapstructure:"password"`
		Database        string `mapstructure:"database"`
		MaxOpenConns    int    `mapstructure:"max_open_conns"`
		MaxIdleConns    int    `mapstructure:"max_idle_conns"`
		MaxConnLifetime int    `mapstructure:"max_conn_lifetime"`
		MaxIdleTime     int    `mapstructure:"max_idle_time"`
		Timezone        string `mapstructure:"timezone"`
		DNS             string `mapstructure:"dns"`
	}

	Auth struct {
		DBCfg `mapstructure:",squash"`
	}

	Database struct {
		Auth Auth `mapstructure:"auth_svc"`
	}

	LDAP struct {
		URL                string `mapstructure:"url"`
		BindDN             string `mapstructure:"bind_dn"`
		BindPassword       string `mapstructure:"bind_password"`
		BaseDN             string `mapstructure:"base_dn"`
		UserFilter         string `mapstructure:"user_filter"`
		InsecureSkipVerify bool   `mapstructure:"insecure_skip_verify"`
		StartTLS           bool   `mapstructure:"start_tls"`
		MaxIdleConns       int    `mapstructure:"max_idle_conns"`
		TimeoutSeconds     int    `mapstructure:"timeout_seconds"`

		UsernameAttribute string  `mapstructure:"username_attribute"`
		OrgSync           OrgSync `mapstructure:"org_sync"`
	}

	// OrgSync describes how the organisation is laid out in LDAP and when to read it.
	OrgSync struct {
		// IntervalSeconds between scheduled runs; 0 leaves only manual runs.
		IntervalSeconds int    `mapstructure:"interval_seconds"`
		UnitFilter      string `mapstructure:"unit_filter"`
		// IDAttribute survives renames and moves; the DN is used when an entry lacks it.
		IDAttribute    string `mapstructure:"id_attribute"`
		TitleAttribute string `mapstructure:"title_attribute"`
		// LeaderUnitPrefixes name the OUs that only hold a unit's leaders and are merged into it.
		LeaderUnitPrefixes []string `mapstructure:"leader_unit_prefixes"`
		HeadTitlePrefixes  []string `mapstructure:"head_title_prefixes"`
		// MaxDropPercent aborts a run that would switch off more units or users than this.
		MaxDropPercent int `mapstructure:"max_drop_percent"`
	}

	JWT struct {
		PublicKeyBase64  string `mapstructure:"public_key"`
		PrivateKeyBase64 string `mapstructure:"private_key"`
		publicKey        *rsa.PublicKey
		privateKey       *rsa.PrivateKey

		TokenType                   string `mapstructure:"token_type"`
		AccessTokenExpirySeconds    int    `mapstructure:"access_token_ttl"`
		RefreshTokenExpirySeconds   int    `mapstructure:"refresh_token_ttl"`
		ChallengeTokenExpirySeconds int    `mapstructure:"challenge_token_ttl"`
	}
)

func (c *DBCfg) IsSetupByDNS() bool {
	return c.DNS != ""
}

func (c *DBCfg) Validate() error {
	errs := make([]string, 0, 10)

	if c.IsSetupByDNS() {
		return nil
	}

	if c.Host == "" && c.DNS == "" {
		errs = append(errs, "database host or DNS is required")
	}

	if c.Port == "" && c.DNS == "" {
		errs = append(errs, "database port is required when DNS is not set")
	}

	if c.Username == "" {
		errs = append(errs, "database username is required")
	}

	if c.Password == "" {
		errs = append(errs, "database password is required")
	}

	if c.Database == "" {
		errs = append(errs, "database name is required")
	}

	if c.MaxOpenConns <= 0 {
		errs = append(errs, "database max_open_conns must be greater than 0")
	}

	if c.MaxIdleConns < 0 {
		errs = append(errs, "database max_idle_conns must be greater than or equal to 0")
	}

	if c.MaxConnLifetime < 0 {
		errs = append(errs, "database max_conn_lifetime must be greater than or equal to 0")
	}

	if c.MaxIdleTime < 0 {
		errs = append(errs, "database max_idle_time must be greater than or equal to 0")
	}

	if len(errs) > 0 {
		return fmt.Errorf("database config validation errors: %s", strings.Join(errs, "; "))
	}

	return nil
}

func (l *LDAP) Validate() error {
	errs := make([]string, 0, 5)

	if l.URL == "" {
		errs = append(errs, "LDAP_URL is required when LDAP is enabled")
	}
	if l.BindDN == "" || l.BindPassword == "" {
		errs = append(errs, "LDAP_BIND_DN and LDAP_BIND_PASSWORD are required when LDAP is enabled")
	}
	if l.BaseDN == "" {
		errs = append(errs, "LDAP_BASE_DN is required when LDAP is enabled")
	}
	if !strings.Contains(l.UserFilter, "%s") {
		errs = append(errs, "ldap.user_filter must contain exactly one %s placeholder")
	}
	if l.UsernameAttribute == "" {
		errs = append(errs, "ldap.username_attribute is required")
	}
	if l.OrgSync.IntervalSeconds < 0 {
		errs = append(errs, "ldap.org_sync.interval_seconds must not be negative")
	}
	if l.OrgSync.UnitFilter == "" || l.OrgSync.TitleAttribute == "" {
		errs = append(errs, "ldap.org_sync.unit_filter and title_attribute are required")
	}
	if p := l.OrgSync.MaxDropPercent; p <= 0 || p > 100 {
		errs = append(errs, "ldap.org_sync.max_drop_percent must be between 1 and 100")
	}
	if len(errs) > 0 {
		return fmt.Errorf("LDAP config validation errors: %s", strings.Join(errs, "; "))
	}

	return nil
}

func (r Redis) SentinelNodes() []string {
	var nodes []string
	for _, addr := range strings.Split(r.SentinelAddrs, ",") {
		if addr = strings.TrimSpace(addr); addr != "" {
			nodes = append(nodes, addr)
		}
	}
	return nodes
}

func (r Redis) validateSentinel() error {
	nodes := r.SentinelNodes()
	if len(nodes) == 0 {
		return nil
	}
	if r.SentinelMaster == "" {
		return errors.New("REDIS_SENTINEL_MASTER is required")
	}
	for _, addr := range nodes {
		if host, port, err := net.SplitHostPort(addr); err != nil || host == "" || port == "" {
			return fmt.Errorf("REDIS_SENTINEL_ADDRS entry %q must be host:port", addr)
		}
	}
	return nil
}

func (r *Redis) Validate() error {
	errs := make([]string, 0, 5)

	if len(r.SentinelNodes()) > 0 {
		if err := r.validateSentinel(); err != nil {
			errs = append(errs, err.Error())
		}
	} else {
		if r.Host == "" {
			errs = append(errs, "REDIS_HOST is required")
		}
		if r.Port == "" {
			errs = append(errs, "REDIS_PORT is required")
		}
	}
	if r.PoolSize <= 0 {
		errs = append(errs, "redis.pool_size must be greater than 0")
	}
	if r.MinIdleConns < 0 {
		errs = append(errs, "redis.min_idle_conns must be greater than or equal to 0")
	}
	if r.MaxRetries < 0 {
		errs = append(errs, "redis.max_retries must be greater than or equal to 0")
	}

	if len(errs) > 0 {
		return fmt.Errorf("Redis config validation errors: %s", strings.Join(errs, "; "))
	}

	return nil
}

func (j *JWT) PublicKey() *rsa.PublicKey {
	if j.publicKey != nil {
		return j.publicKey
	}

	// Decode the base64-encoded public key and parse it into an *rsa.PublicKey
	bytes, err := base64.StdEncoding.DecodeString(j.PublicKeyBase64)
	if err != nil {
		panic(fmt.Sprintf("failed to decode public key: %v", err))
	}

	pubKey, err := jwt.ParseRSAPublicKeyFromPEM(bytes)
	if err != nil {
		panic(fmt.Sprintf("failed to parse public key: %v", err))
	}

	j.publicKey = pubKey
	return j.publicKey
}

func (j *JWT) PrivateKey() *rsa.PrivateKey {
	if j.privateKey != nil {
		return j.privateKey
	}

	// Decode the base64-encoded private key and parse it into an *rsa.PrivateKey
	bytes, err := base64.StdEncoding.DecodeString(j.PrivateKeyBase64)
	if err != nil {
		panic(fmt.Sprintf("failed to decode private key: %v", err))
	}

	privKey, err := jwt.ParseRSAPrivateKeyFromPEM(bytes)
	if err != nil {
		panic(fmt.Sprintf("failed to parse private key: %v", err))
	}

	j.privateKey = privKey
	return j.privateKey
}

func (j *JWT) GetTokenType() string {
	if j.TokenType == "" {
		return DefaultTokenType
	}
	return j.TokenType
}

func (j *JWT) GetAccessTokenExpiry() time.Duration {
	if j.AccessTokenExpirySeconds <= 0 {
		return DefaultAccessTTL
	}
	return time.Duration(j.AccessTokenExpirySeconds) * time.Second
}

func (j *JWT) GetRefreshTokenExpiry() time.Duration {
	if j.RefreshTokenExpirySeconds <= 0 {
		return DefaultRefreshTTL
	}
	return time.Duration(j.RefreshTokenExpirySeconds) * time.Second
}

func (j *JWT) GetChallengeTokenExpiry() time.Duration {
	if j.ChallengeTokenExpirySeconds <= 0 {
		return DefaultChallengeTTL
	}
	return time.Duration(j.ChallengeTokenExpirySeconds) * time.Second
}

func (j *JWT) Validate() error {
	errs := make([]string, 0, 5)

	if j.PrivateKeyBase64 == "" {
		errs = append(errs, "PRIVATE_KEY_B64 is required")
	}

	if j.PublicKeyBase64 == "" {
		errs = append(errs, "PUBLIC_KEY_B64 is required")
	}

	if len(errs) > 0 {
		return fmt.Errorf("JWT config validation errors: %s", strings.Join(errs, "; "))
	}

	return nil
}

func (l *LDAP) GetMaxIdleConns() int {
	if l.MaxIdleConns <= 0 {
		return LDAPMaxIdleConns
	}
	return min(l.MaxIdleConns, LDAPMaxIdleConns)
}

type Config struct {
	App      App      `mapstructure:"app"`
	GRPC     GRPC     `mapstructure:"grpc"`
	HTTP     HTTP     `mapstructure:"http"`
	Redis    Redis    `mapstructure:"redis"`
	Database Database `mapstructure:"database"`
	LDAP     LDAP     `mapstructure:"ldap"`
	JWT      JWT      `mapstructure:"jwt"`
}

func (c Config) Validate() {
	if c.HTTP.Port == "" {
		panic("HTTP_PORT is required")
	}
	if c.GRPC.Port == "" {
		panic("GRPC_PORT is required")
	}
	if c.App.InternalSecret == "" {
		panic("INTERNAL_SECRET is required")
	}
	if c.App.OtlpLoggerAddr == "" {
		panic("OTLP logger address is required")
	}

	if err := c.Database.Auth.Validate(); err != nil {
		panic("AuthSvc database validation: " + err.Error())
	}

	if err := c.Redis.Validate(); err != nil {
		panic("Redis validation: " + err.Error())
	}

	if err := c.LDAP.Validate(); err != nil {
		panic("LDAP validation: " + err.Error())
	}

	if err := c.JWT.Validate(); err != nil {
		panic("JWT validation: " + err.Error())
	}
	c.JWT.PublicKey()  // Ensure public key is valid
	c.JWT.PrivateKey() // Ensure private key is valid
}
