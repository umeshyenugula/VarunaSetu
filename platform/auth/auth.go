// Package auth provides organisation management, membership, and role-based
// access control (RBAC) with strict organisation isolation for VarunaSetu.
package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Role string

const (
	RolePlatformAdmin     Role = "platform_admin"
	RoleOrgAdmin          Role = "org_admin"
	RoleBuildingManager   Role = "building_manager"
	RoleDeviceOperator    Role = "device_operator"
	RoleAuditor           Role = "auditor"
	RoleReadOnlyAuthority Role = "read_only_authority"
)

var validRoles = map[Role]bool{
	RolePlatformAdmin:     true,
	RoleOrgAdmin:          true,
	RoleBuildingManager:   true,
	RoleDeviceOperator:    true,
	RoleAuditor:           true,
	RoleReadOnlyAuthority: true,
}

func IsValidRole(r Role) bool {
	return validRoles[r]
}

type Organisation struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Membership struct {
	ID             string    `json:"id"`
	OrganisationID string    `json:"organisation_id"`
	UserID         string    `json:"user_id"`
	Email          string    `json:"email,omitempty"`
	Role           Role      `json:"role"`
	APIKeyHash     string    `json:"-"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
}

type Principal struct {
	UserID         string `json:"user_id"`
	OrganisationID string `json:"organisation_id"`
	Role           Role   `json:"role"`
}

var (
	ErrUnauthenticated = errors.New("auth: unauthenticated")
	ErrForbidden       = errors.New("auth: forbidden")
	ErrInvalidRole     = errors.New("auth: invalid role")
)

type ctxKey string

const principalCtxKey ctxKey = "varunasetu-principal"

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey, p)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalCtxKey).(Principal)
	return p, ok
}

func HashAPIKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// CheckOrgAccess enforces organisation isolation. Platform admins and read-only
// city authorities can inspect cross-org aggregated/authorized views; normal
// org members are strictly isolated to their own organisation.
func (p Principal) CheckOrgAccess(orgID string) error {
	if p.Role == RolePlatformAdmin {
		return nil
	}
	if p.Role == RoleReadOnlyAuthority {
		return nil
	}
	if orgID == "" || p.OrganisationID != orgID {
		return ErrForbidden
	}
	return nil
}

func (p Principal) CanManageOrg() bool {
	return p.Role == RolePlatformAdmin || p.Role == RoleOrgAdmin
}

func (p Principal) CanWriteBuilding() bool {
	return p.Role == RolePlatformAdmin || p.Role == RoleOrgAdmin || p.Role == RoleBuildingManager
}

func (p Principal) CanOperateDevices() bool {
	return p.Role == RolePlatformAdmin || p.Role == RoleOrgAdmin || p.Role == RoleBuildingManager || p.Role == RoleDeviceOperator
}

func (p Principal) CanReadAudit() bool {
	return p.Role == RolePlatformAdmin || p.Role == RoleOrgAdmin || p.Role == RoleAuditor || p.Role == RoleReadOnlyAuthority
}

func (p Principal) CanViewPrivateBuildingDetails(orgID string) bool {
	if p.Role == RolePlatformAdmin {
		return true
	}
	if p.Role == RoleReadOnlyAuthority {
		return false // authority sees aggregated/city views, not private occupancy/exact coords
	}
	return p.OrganisationID == orgID
}

// CanAccessGroundTruth ensures simulation ground truth is strictly restricted
// to simulation evaluators / platform admins and never exposed to production telemetry roles.
func (p Principal) CanAccessGroundTruth() bool {
	return p.Role == RolePlatformAdmin || p.Role == RoleAuditor
}

type KeyLookup interface {
	LookupAPIKey(ctx context.Context, keyHash string) (Membership, error)
}

// ExtractAPIKey reads X-API-Key or Authorization: Bearer <key>.
func ExtractAPIKey(r *http.Request) string {
	if k := strings.TrimSpace(r.Header.Get("X-API-Key")); k != "" {
		return k
	}
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
		return strings.TrimSpace(authz[7:])
	}
	return ""
}
