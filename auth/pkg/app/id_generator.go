package app

type IDGenerator interface {
	Gen() (string, error)
}
