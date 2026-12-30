package token

import "time"

const (
	DefaultAccessTTL     = 30 * time.Minute
	DefaultRefreshTTL    = 24 * time.Hour
	DefaultChallengeTTL  = 3 * time.Minute
	DefaultRefreshLength = 32
	DefaultTokenType     = "Bearer"
)

type Config struct {
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	ChallengeTTL  time.Duration
	RefreshLength int
	TokenType     string
}

func (c *Config) GetAccessTLL() time.Duration {
	if c.AccessTTL <= 0 {
		return DefaultAccessTTL
	}
	return c.AccessTTL
}

func (c *Config) GetChallengeTTL() time.Duration {
	if c.ChallengeTTL <= 0 {
		return DefaultChallengeTTL
	}
	return c.ChallengeTTL
}

func (c *Config) GetRefreshTTL() time.Duration {
	if c.RefreshTTL <= 0 {
		return DefaultRefreshTTL
	}
	return c.RefreshTTL
}

func (c *Config) GetRefreshLength() int {
	if c.RefreshLength <= 0 {
		return DefaultRefreshLength
	}
	return c.RefreshLength
}

func (c *Config) GetTokenType() string {
	if c.TokenType == "" {
		return DefaultTokenType
	}
	return c.TokenType
}
