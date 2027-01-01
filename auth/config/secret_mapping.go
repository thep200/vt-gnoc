package config

var secretsMap = map[string]string{
	"app.mode":            "MODE",
	"app.otlp_addr":       "OTLP_ADDR",
	"app.internal_secret": "INTERNAL_SECRET",
	"grpc.port":           "GRPC_PORT",
	"http.port":           "HTTP_PORT",

	// Redis
	"redis.host":              "REDIS_HOST",
	"redis.port":              "REDIS_PORT",
	"redis.password":          "REDIS_PASSWORD",
	"redis.username":          "REDIS_USERNAME",
	"redis.sentinel_addrs":    "REDIS_SENTINEL_ADDRS",
	"redis.sentinel_master":   "REDIS_SENTINEL_MASTER",
	"redis.sentinel_password": "REDIS_SENTINEL_PASSWORD",

	// Database
	"database.auth_svc.database": "DB_AUTH_SVC_DATABASE",
	"database.auth_svc.host":     "DB_AUTH_SVC_HOST",
	"database.auth_svc.port":     "DB_AUTH_SVC_PORT",
	"database.auth_svc.username": "DB_AUTH_SVC_USERNAME",
	"database.auth_svc.password": "DB_AUTH_SVC_PASSWORD",

	// Ldap
	"ldap.url":           "LDAP_URL",
	"ldap.bind_dn":       "LDAP_BIND_DN",
	"ldap.bind_password": "LDAP_BIND_PASSWORD",
	"ldap.base_dn":       "LDAP_BASE_DN",
	"ldap.user_filter":   "LDAP_USER_FILTER",

	"ldap.username_attribute":        "LDAP_USERNAME_ATTRIBUTE",
	"ldap.org_sync.interval_seconds": "LDAP_SYNC_INTERVAL",
	"ldap.org_sync.unit_filter":      "LDAP_UNIT_FILTER",

	// JWT
	"jwt.public_key":          "PUBLIC_KEY_B64",
	"jwt.private_key":         "PRIVATE_KEY_B64",
	"jwt.access_token_ttl":    "ACCESS_TOKEN_TTL",
	"jwt.refresh_token_ttl":   "REFRESH_TOKEN_TTL",
	"jwt.challenge_token_ttl": "CHALLENGE_TOKEN_TTL",
}
