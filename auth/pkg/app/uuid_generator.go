package app

import "github.com/google/uuid"

type uuidGoogle struct{}

var _ IDGenerator = (*uuidGoogle)(nil)

func NewGoogleUUID() *uuidGoogle {
	return &uuidGoogle{}
}

func (u *uuidGoogle) Gen() (string, error) {
	id, err := uuid.NewUUID()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}
