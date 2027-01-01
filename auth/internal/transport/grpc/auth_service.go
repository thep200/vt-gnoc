package grpc

import (
	"context"
	"errors"

	"auth-svc/gen/proto/authsvcpb"
	"auth-svc/internal/directory"
	"auth-svc/internal/org"
	"auth-svc/internal/token"
	"auth-svc/pkg/log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TokenManager interface {
	Verify(ctx context.Context, token string) (*token.Claims, error)
	VerifyRefreshToken(ctx context.Context, token string) (*token.Claims, error)
	Refresh(ctx context.Context, refreshTokenID string) (*token.Grant, error)
}

type UserReader interface {
	GetByID(ctx context.Context, id string) (*directory.User, error)
	ListPermissionCodes(ctx context.Context, userID string) ([]string, error)
}

type Organisation interface {
	Snapshot(ctx context.Context) (*org.Snapshot, error)
	Sync(ctx context.Context) (*org.Result, error)
	SetManualHead(ctx context.Context, unitID, userID, actorID string) error
}

// AuthService answers other services. It reads the database on every call, so
// a revoked token, a disabled user or a removed role takes effect at once.
type AuthService struct {
	authsvcpb.UnimplementedAuthServiceServer

	tokens TokenManager
	users  UserReader
	org    Organisation
	logger log.Logger
}

func NewAuthService(tokens TokenManager, users UserReader, organisation Organisation, logger log.Logger) *AuthService {
	return &AuthService{tokens: tokens, users: users, org: organisation, logger: logger}
}

func (s *AuthService) VerifyToken(ctx context.Context, req *authsvcpb.VerifyTokenRequest) (*authsvcpb.VerifyTokenResponse, error) {
	claims, err := s.tokens.Verify(ctx, req.GetToken())
	if err != nil {
		return &authsvcpb.VerifyTokenResponse{}, nil
	}
	user, err := s.activeUser(ctx, claims.UserID)
	if err != nil {
		return nil, s.fail(ctx, "verify token", err)
	}
	if user == nil {
		return &authsvcpb.VerifyTokenResponse{}, nil
	}
	return &authsvcpb.VerifyTokenResponse{Valid: true, UserId: user.ID}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, req *authsvcpb.RefreshTokenRequest) (*authsvcpb.RefreshTokenResponse, error) {
	claims, err := s.tokens.VerifyRefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}
	user, err := s.activeUser(ctx, claims.UserID)
	if err != nil {
		return nil, s.fail(ctx, "refresh token", err)
	}
	if user == nil {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}
	grant, err := s.tokens.Refresh(ctx, claims.ID)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}
	return &authsvcpb.RefreshTokenResponse{AccessToken: grant.AccessToken, RefreshToken: grant.RefreshToken}, nil
}

func (s *AuthService) CheckPermission(ctx context.Context, req *authsvcpb.CheckPermissionRequest) (*authsvcpb.CheckPermissionResponse, error) {
	if req.GetUserId() == "" || req.GetPermission() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and permission are required")
	}
	user, err := s.activeUser(ctx, req.GetUserId())
	if err != nil {
		return nil, s.fail(ctx, "check permission", err)
	}
	if user == nil {
		return &authsvcpb.CheckPermissionResponse{}, nil
	}
	if user.IsSuperAdmin {
		return &authsvcpb.CheckPermissionResponse{HasPermission: true}, nil
	}
	granted, err := s.users.ListPermissionCodes(ctx, user.ID)
	if err != nil {
		return nil, s.fail(ctx, "check permission", err)
	}
	for _, code := range granted {
		if code == req.GetPermission() {
			return &authsvcpb.CheckPermissionResponse{HasPermission: true}, nil
		}
	}
	return &authsvcpb.CheckPermissionResponse{}, nil
}

func (s *AuthService) GetOrgSnapshot(ctx context.Context, _ *authsvcpb.GetOrgSnapshotRequest) (*authsvcpb.GetOrgSnapshotResponse, error) {
	snapshot, err := s.org.Snapshot(ctx)
	if err != nil {
		return nil, s.fail(ctx, "org snapshot", err)
	}
	out := &authsvcpb.GetOrgSnapshotResponse{}
	for _, u := range snapshot.Units {
		out.Units = append(out.Units, &authsvcpb.OrgUnit{
			Id: u.ID, ParentId: u.ParentID, Name: u.Name, UnitType: u.Type,
			HeadUserId: u.HeadUserID, HeadSource: u.HeadSource,
		})
	}
	for _, e := range snapshot.Employees {
		out.Employees = append(out.Employees, &authsvcpb.Employee{
			UserId: e.UserID, Username: e.Username, FullName: e.FullName, Email: e.Email, Title: e.Title, UnitId: e.UnitID,
		})
	}
	for _, r := range snapshot.Roles {
		out.Roles = append(out.Roles, &authsvcpb.Role{Id: r.ID, Name: r.Name, UserIds: r.UserIDs})
	}
	return out, nil
}

func (s *AuthService) SyncOrg(ctx context.Context, _ *authsvcpb.SyncOrgRequest) (*authsvcpb.SyncOrgResponse, error) {
	result, err := s.org.Sync(ctx)
	if errors.Is(err, org.ErrTooManyRemoved) {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	if err != nil {
		return nil, s.fail(ctx, "sync org", err)
	}
	return &authsvcpb.SyncOrgResponse{
		Units: int32(result.Units), Users: int32(result.Users), UnitsWithoutHead: int32(len(result.UnitsWithoutHead)),
	}, nil
}

func (s *AuthService) SetUnitHead(ctx context.Context, req *authsvcpb.SetUnitHeadRequest) (*authsvcpb.SetUnitHeadResponse, error) {
	if req.GetUnitId() == "" {
		return nil, status.Error(codes.InvalidArgument, "unit_id is required")
	}
	err := s.org.SetManualHead(ctx, req.GetUnitId(), req.GetUserId(), req.GetActorId())
	switch {
	case errors.Is(err, directory.ErrNotFound):
		return nil, status.Error(codes.NotFound, "unit or user not found")
	case errors.Is(err, directory.ErrInvalidInput):
		return nil, status.Error(codes.InvalidArgument, err.Error())
	case err != nil:
		return nil, s.fail(ctx, "set unit head", err)
	}
	return &authsvcpb.SetUnitHeadResponse{}, nil
}

// activeUser returns nil when the user does not exist or is disabled.
func (s *AuthService) activeUser(ctx context.Context, id string) (*directory.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if errors.Is(err, directory.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if user.Status != directory.UserStatusActive {
		return nil, nil
	}
	return user, nil
}

func (s *AuthService) fail(ctx context.Context, what string, err error) error {
	s.logger.Error(ctx, what+" failed", "error", err)
	return status.Error(codes.Internal, what+" failed")
}
