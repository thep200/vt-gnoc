// Package authclient calls the auth service over gRPC.
package authclient

import (
	"context"
	"fmt"
	"time"

	"service-request/gen/proto/authsvcpb"
	"service-request/internal/apperr"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	callTimeout = 5 * time.Second
	// An LDAP sync reads the whole directory.
	syncTimeout = 60 * time.Second
	// The organisation arrives in one message; the gRPC default of 4 MiB is close to a few thousand people.
	maxMessageSize = 32 << 20
)

type Client struct {
	conn *grpc.ClientConn
	api  authsvcpb.AuthServiceClient
}

func New(addr, internalSecret string) (*Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(maxMessageSize)),
		grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			return invoke(metadata.AppendToOutgoingContext(ctx, "x-internal-secret", internalSecret), method, req, reply, cc, opts...)
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("auth client: %w", err)
	}
	return &Client{conn: conn, api: authsvcpb.NewAuthServiceClient(conn)}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

// VerifyToken returns the user the access token belongs to, or "" when it is not valid.
func (c *Client) VerifyToken(ctx context.Context, token string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	res, err := c.api.VerifyToken(ctx, &authsvcpb.VerifyTokenRequest{Token: token})
	if err != nil {
		return "", translate(err)
	}
	if !res.GetValid() {
		return "", nil
	}
	return res.GetUserId(), nil
}

func (c *Client) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	res, err := c.api.CheckPermission(ctx, &authsvcpb.CheckPermissionRequest{UserId: userID, Permission: permission})
	if err != nil {
		return false, translate(err)
	}
	return res.GetHasPermission(), nil
}

func (c *Client) OrgSnapshot(ctx context.Context) (*authsvcpb.GetOrgSnapshotResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*callTimeout)
	defer cancel()
	res, err := c.api.GetOrgSnapshot(ctx, &authsvcpb.GetOrgSnapshotRequest{})
	return res, translate(err)
}

func (c *Client) SyncLDAP(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	_, err := c.api.SyncOrg(ctx, &authsvcpb.SyncOrgRequest{})
	if status.Code(err) == codes.FailedPrecondition {
		return apperr.Conflict("LDAP thiếu quá nhiều bản ghi so với lần trước nên không đồng bộ. Hãy kiểm tra LDAP")
	}
	return translate(err)
}

func (c *Client) SetUnitHead(ctx context.Context, unitID, userID, actorID string) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	_, err := c.api.SetUnitHead(ctx, &authsvcpb.SetUnitHeadRequest{UnitId: unitID, UserId: userID, ActorId: actorID})
	switch status.Code(err) {
	case codes.NotFound:
		return apperr.NotFound("đơn vị hoặc người dùng")
	case codes.InvalidArgument:
		return apperr.Invalid("Đơn vị hoặc người dùng đã ngừng hoạt động")
	}
	return translate(err)
}

// translate hides the transport: whatever goes wrong between the services is
// not the caller's fault, and must never be read as "not allowed" or "allowed".
func translate(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", apperr.Unavailable("Dịch vụ xác thực tạm thời không phản hồi"), err)
}
