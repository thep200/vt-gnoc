package config

import (
	"context"
)

type MockLoader struct{}

var _ Loader = (*MockLoader)(nil)

func (*MockLoader) Load(_ context.Context) (*Config, error) {
	c := &Config{
		App: App{
			Mode:           "debug",
			Name:           "op_autoaction",
			OtlpLoggerAddr: "localhost:4317",
			InternalSecret: "secret",
		},

		HTTP: HTTP{
			Port: "4011",
		},

		GRPC: GRPC{
			Port:        "4001",
			Reflectable: true,
		},

		Redis: Redis{
			Host:         "127.0.0.1",
			Port:         "6379",
			Username:     "default",
			Password:     "root",
			PoolSize:     10,
			MaxRetries:   3,
			DialTimeout:  5,
			ReadTimeout:  5,
			WriteTimeout: 5,
		},

		Database: Database{
			Auth: Auth{
				DBCfg: DBCfg{
					Host:            "127.0.0.1",
					Port:            "5432",
					Username:        "thep200",
					Password:        "root",
					Database:        "op_autoactions",
					MaxOpenConns:    10,
					MaxIdleConns:    5,
					MaxConnLifetime: 300,
					MaxIdleTime:     300,
				},
			},
		},

		LDAP: LDAP{
			URL:          "ldap://localhost:389",
			BaseDN:       "dc=example,dc=com",
			BindDN:       "cn=admin,dc=example,dc=com",
			BindPassword: "admin",
			UserFilter:   "(&(objectCategory=person)(objectClass=user)(sAMAccountName=%s))",

			UsernameAttribute: "sAMAccountName",
			OrgSync: OrgSync{
				UnitFilter:     "(objectClass=organizationalUnit)",
				TitleAttribute: "title",
				MaxDropPercent: 20,
			},
		},

		JWT: JWT{
			PublicKeyBase64:             "LS0tLS1CRUdJTiBQVUJMSUMgS0VZLS0tLS0KTUlJQklqQU5CZ2txaGtpRzl3MEJBUUVGQUFPQ0FROEFNSUlCQ2dLQ0FRRUEyNkpXU3k2WkkyR0lQMm94SVZSQQo2S05HaURqUDVMOG9UakpHa2dHN3JaYWdJWmpZbFdIUE1YOUtLN0o3aWJUTGNxM0RzU2RFS3FFSURnVXJ2RHF5CnVpemxva1NtR1pVMGY1TXN3dGNIdk93VXl4MSs0a0tzR3ltNllzU0U0cjJDYjdUMUc0Y2dKQzBwN1IrYmdUVWUKK3JWVU1WbkdLYTBwYVJhK0FicjJFcmhMUEVaSWl2Qyt4NkdZYWpHN25FNmFvK21sUWpkRGFXS1NmKzZXL3ZSZQpFaUhXQU5iVlIvTDZxbDA2U2lyRnRoM1NKRnkzcHdVdTNsdjA5cHBQSU5rUm9aNDZsWXNqSkM2Y09kVXFBU2ZHCmJNT0hmM3ZYUnpUSjBxVHkzOXdxZ2R5WndUVXIvR2s0dEJhZFdYWG5tdXQ2alArdm1JRXI3Q05jV2tKMkVqdGYKK3dJREFRQUIKLS0tLS1FTkQgUFVCTElDIEtFWS0tLS0tCg==",
			PrivateKeyBase64:            "LS0tLS1CRUdJTiBQUklWQVRFIEtFWS0tLS0tCk1JSUV2Z0lCQURBTkJna3Foa2lHOXcwQkFRRUZBQVNDQktnd2dnU2tBZ0VBQW9JQkFRRGJvbFpMTHBrallZZy8KYWpFaFZFRG9vMGFJT00va3Z5aE9Na2FTQWJ1dGxxQWhtTmlWWWM4eGYwb3JzbnVKdE10eXJjT3hKMFFxb1FnTwpCU3U4T3JLNkxPV2lSS1labFRSL2t5ekMxd2U4N0JUTEhYN2lRcXdiS2JwaXhJVGl2WUp2dFBVYmh5QWtMU250Ckg1dUJOUjc2dFZReFdjWXByU2xwRnI0QnV2WVN1RXM4UmtpSzhMN0hvWmhxTWJ1Y1RwcWo2YVZDTjBOcFlwSi8KN3BiKzlGNFNJZFlBMXRWSDh2cXFYVHBLS3NXMkhkSWtYTGVuQlM3ZVcvVDJtazhnMlJHaG5qcVZpeU1rTHB3NQoxU29CSjhac3c0ZC9lOWRITk1uU3BQTGYzQ3FCM0puQk5TdjhhVGkwRnAxWmRlZWE2M3FNLzYrWWdTdnNJMXhhClFuWVNPMS83QWdNQkFBRUNnZ0VBU0NJazNVUk1uMFlsRFU2L0hBY2oya1Bsb2srbVY2WkFnbzRZaDFOeVpDeVkKSXZDa0VVdXlWTHROak5SdHBtaHVlUmVBc2VvSGhVaWw4SlRhTEZQSzUwSmZtTStiRGNQbkhnOGtJRW1uRFBFcwpVeGs0MXU2MnY2VVF4ZWR0RFZyWVAvL2FrRlBzeG5UZTFEWVJTSG85MW5FL1dZWDJnekdQN0NlLzk2bURyOW1qCmI2L2ZxbjFsZTQ4Si9NWVF5N2RFL2paYmNlTnpXYVB6Vzh6eElVV0I4bGtUMGJabWlFUStHbmtsTUJSTXBLWmYKRXZlcW1KbkFtejYwUjhwY0JINHAyaXB2QWd1K1U3UmFsbEgyUE9kaS9LMHpHaWpmWjNYRXFtbjd2SmhHaFVBUQpVK2tjNmhSN3lnajc5dDNVOVZYd2tVMU85NjJDd05UUkV1WmJncWRPZ1FLQmdRRHl2emFiYzgwRjd2anRJQ3dMCjZoVEoweEZ4MDJLcjlIS2NvVi90bWV2UWxxZ1pqMGdna28zeXd0OGlKUFI1YS9td0U5ankyeW9GMEg1QmIxZ0IKQzlIR2F1bFBubUVwLytuR1RFV2JOcWdYdHRXMkFQdHltTk9ZZ1hJbXBHTlVYZG5MZzhGZjFBMkhZRTVxbkhjaApwT0pHQnQzWDJrdFpQQUdQTURvM00rR3VVUUtCZ1FEbm9CV2hkRHNVNUdkVW5DN3FQVlZ5dmlmR0dtWDNLaEFiCjdxSk1qTVpLVHZVR011d3YvYUMxaFIzbThENWdpNUYybHNrcGFmRnBPSUJSVGVaa2pSVFRJWWhUaDNraUhESmwKbnFDdGxkeVk2Nit3TXd4VytjV1M4RUhPUzRFc0wzSWNwTVNGcVZFYjNXZ2U4dXgxaGFFN1NlRlQveVRuc0M5SwpQZUN1cUVXYWl3S0JnUUMxak1zVGtwVTVKZFNvekpJRXl5cUhFOFFOUkpLY2xyT05iNmdtTlNOSUd4VllJSEJLClpER2o2WmttbVVyNjhRV0thaDJzN0x0T0kvUDVqb1BjTEhIVkd5cXBzSU5zL1FoamxiSE5keUJhdEJTOERab0IKeUVrZzIxZDdqU0Q0L1VRaDBNVzBuUTBOUGJzSVEwTmFOMDVBSDJ5VnZwN3grMDRUUUhlWng4UzNNUUtCZ0ZsQQpPVFdHV1FHNjVRb1lTSWVmN0o0VEliWlhFN1ZDc3dSZ1ZvK1NxeEdWRFJzL1lmMDRDTVlKTGpWL216bU9iaFc1CkVuaHZ4ME1aTDNDa3lNTTBEYk14TjV1Z0Z4QUt0MnlxekJVM0t0S045cHU1ZithL3hkN1J6em1UcEltSEdyeG8KelFVSDhpWC9rWkJqWUxRRU10VnFxWFc1V2RvZzdJZjZBZXFyRW03ekFvR0JBTjNGOWtOUjRMY0FPMnlMcDJmSgpnZzRjWFFqU3NINmtLUFo5WkdvYkcvcmtBNTBLREJxTEY1QkNLc3U4RkhyWnkyMDNtWVVjRmNMRjRKam84TWMyCkQ3bUNhTk11ZE55bXNmaElHUFFkcXZRZHNNL2x4NTNGd29MaGJKQWRSYjM4ODgyRjJrTldhTUZQWXJYaHBhVEUKNjNKT01FRDdpeEFXSTA1emJkc2lqc28wCi0tLS0tRU5EIFBSSVZBVEUgS0VZLS0tLS0K",
			AccessTokenExpirySeconds:    3600,
			RefreshTokenExpirySeconds:   604800,
			ChallengeTokenExpirySeconds: 3600,
			TokenType:                   "Bearer",
		},
	}

	c.Validate()

	return c, nil
}
