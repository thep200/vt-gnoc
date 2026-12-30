package authz

import (
	"auth-svc/internal/directory"
	"auth-svc/pkg/log"
)

type CtxCheckerDB struct {
	userStore directory.UserStore
	logger    log.Logger
}

var _ CtxChecker = (*CtxCheckerDB)(nil)

func NewCtxCheckerDB(userStore directory.UserStore, logger log.Logger) *CtxCheckerDB {
	return &CtxCheckerDB{
		userStore: userStore,
		logger:    logger,
	}
}

func (c *CtxCheckerDB) CheckFn(args ...any) (any, error) {
	if len(args) == 0 {
		return false, nil
	}

	authCtx, ok := args[0].(*AuthorizationContext)
	if !ok {
		return false, nil
	}

	if authCtx == nil {
		return false, nil
	}

	return true, nil
}
