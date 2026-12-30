package app

type Mode string

const (
	LOCAL Mode = "local"
	DEV   Mode = "dev"
	UAT   Mode = "uat"
	PROD  Mode = "prod"
)

func Normalize(name string) string {
	switch name {
	default:
		return "local"
	case "prod", "production", "release":
		return "prod"
	case "uat", "staging", "test":
		return "uat"
	case "dev", "development", "develop":
		return "dev"
	}
}

func Str2Mode(name string) Mode {
	return Mode(Normalize(name))
}

func (m Mode) String() string {
	return Normalize(string(m))
}

func (m Mode) IsDevelopment() bool {
	return m == "dev" || m == "development" || m == "develop" || m == "local"
}

func (m Mode) IsUAT() bool {
	return m == "uat" || m == "staging" || m == "test"
}

func (m Mode) IsProduction() bool {
	return m == "prod" || m == "production" || m == "release"
}

func (m Mode) IsLocal() bool {
	return m == "local" || m == "debug"
}
