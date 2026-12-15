// Package authz — авторизация в сервисах AI-платформы (модуль 9):
// роли и права, области ключей API, изоляция команд, проверка в HTTP и gRPC.
package authz

import (
	"context"
	"errors"
	"strings"
)

// Permission — действие над типом ресурса: "kb:read", "chat:invoke".
type Permission string

const (
	ChatInvoke Permission = "chat:invoke"
	KBRead     Permission = "kb:read"
	KBWrite    Permission = "kb:write"
	KeysManage Permission = "keys:manage"
	UsageRead  Permission = "usage:read"
)

// Principal — кто делает запрос: человек или программа с ключом API.
type Principal struct {
	ID     string
	Tenant string   // команда; данные команд не пересекаются
	Roles  []string // что разрешено владельцу
	// Scopes — ограничения ключа. Пусто — ключ без ограничений (вход
	// человека через SSO). Ключ никогда не даёт больше прав, чем роль.
	Scopes []string
}

// Policy — роли и их права. Хранится в коде и проходит ревью, как код.
type Policy map[string][]Permission

// Default — роли AI-платформы.
var Default = Policy{
	"viewer":    {KBRead, UsageRead},
	"developer": {KBRead, KBWrite, ChatInvoke, UsageRead},
	"admin":     {KBRead, KBWrite, ChatInvoke, UsageRead, KeysManage},
}

var (
	ErrUnauthenticated = errors.New("authz: не аутентифицирован")
	ErrForbidden       = errors.New("authz: нет прав")
	// ErrNotFound для чужих ресурсов: не выдаём, что ресурс существует.
	ErrNotFound = errors.New("authz: не найдено")
)

// Allowed — право есть у одной из ролей и покрыто областями ключа.
func (pol Policy) Allowed(p Principal, perm Permission) bool {
	byRole := false
	for _, r := range p.Roles {
		for _, granted := range pol[r] {
			if granted == perm {
				byRole = true
			}
		}
	}
	if !byRole {
		return false
	}
	return len(p.Scopes) == 0 || ScopesCover(p.Scopes, perm)
}

// ScopesCover — область "kb:read" разрешает ровно kb:read, "kb:*" — всё про
// базы знаний, "*" — всё.
func ScopesCover(scopes []string, perm Permission) bool {
	res, _, _ := strings.Cut(string(perm), ":")
	for _, s := range scopes {
		if s == "*" || s == string(perm) || s == res+":*" {
			return true
		}
	}
	return false
}

// Check — проверка права для запроса из контекста.
func (pol Policy) Check(ctx context.Context, perm Permission) error {
	p, ok := FromContext(ctx)
	if !ok {
		return ErrUnauthenticated
	}
	if !pol.Allowed(p, perm) {
		return ErrForbidden
	}
	return nil
}

// SameTenant — изоляция команд: ресурс другой команды выглядит как
// несуществующий.
func SameTenant(ctx context.Context, resourceTenant string) error {
	p, ok := FromContext(ctx)
	if !ok {
		return ErrUnauthenticated
	}
	if p.Tenant == "" || p.Tenant != resourceTenant {
		return ErrNotFound
	}
	return nil
}

type ctxKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
