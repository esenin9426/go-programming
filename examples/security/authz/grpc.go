package authz

import (
	"context"
	"errors"
	"slices"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// UnaryInterceptor проверяет право по таблице «метод → право». Метод, которого
// нет в таблице, запрещён: новый метод без записи в политике не станет
// случайно открытым (deny by default).
func (pol Policy) UnaryInterceptor(methods map[string]Permission) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		perm, ok := methods[info.FullMethod]
		if !ok {
			return nil, status.Error(codes.PermissionDenied, "method is not in the policy")
		}
		if err := pol.Check(ctx, perm); err != nil {
			if errors.Is(err, ErrUnauthenticated) {
				return nil, status.Error(codes.Unauthenticated, "unauthenticated")
			}
			return nil, status.Error(codes.PermissionDenied, "forbidden")
		}
		return h(ctx, req)
	}
}

// ServiceIdentity — авторизация между сервисами по mTLS: клиентский
// сертификат проверил TLS, а здесь решается, какому сервису какой метод
// можно. Идентичность — URI в сертификате в стиле SPIFFE:
// spiffe://aiplatform/gateway.
func ServiceIdentity(allowed map[string][]string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		id, err := PeerIdentity(ctx)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}
		if !slices.Contains(allowed[info.FullMethod], id) {
			return nil, status.Errorf(codes.PermissionDenied, "%s may not call %s", id, info.FullMethod)
		}
		return h(ctx, req)
	}
}

// PeerIdentity достаёт URI из проверенного клиентского сертификата.
func PeerIdentity(ctx context.Context) (string, error) {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return "", errors.New("no peer")
	}
	ti, ok := p.AuthInfo.(credentials.TLSInfo)
	if !ok || len(ti.State.VerifiedChains) == 0 {
		return "", errors.New("no verified client certificate")
	}
	leaf := ti.State.VerifiedChains[0][0]
	if len(leaf.URIs) != 1 {
		return "", errors.New("certificate must have exactly one URI SAN")
	}
	return leaf.URIs[0].String(), nil
}
