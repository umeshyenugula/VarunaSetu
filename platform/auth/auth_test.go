package auth

import (
	"net/http/httptest"
	"testing"
)

func TestRBACAndOrgIsolation(t *testing.T) {
	mgr := Principal{UserID: "u1", OrganisationID: "org-a", Role: RoleBuildingManager}
	if err := mgr.CheckOrgAccess("org-a"); err != nil {
		t.Fatalf("expected org-a access allowed, got %v", err)
	}
	if err := mgr.CheckOrgAccess("org-b"); err != ErrForbidden {
		t.Fatalf("expected ErrForbidden for org-b, got %v", err)
	}
	if !mgr.CanWriteBuilding() {
		t.Fatal("expected building_manager to write buildings")
	}
	if mgr.CanManageOrg() {
		t.Fatal("building_manager must not manage org")
	}
	if mgr.CanAccessGroundTruth() {
		t.Fatal("building_manager must not access simulation ground truth")
	}

	authUser := Principal{UserID: "u-gov", OrganisationID: "city", Role: RoleReadOnlyAuthority}
	if authUser.CanWriteBuilding() {
		t.Fatal("read_only_authority must not write buildings")
	}
	if authUser.CanViewPrivateBuildingDetails("org-a") {
		t.Fatal("read_only_authority must not view private building details")
	}
}

func TestExtractAPIKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-API-Key", "secret-123")
	if got := ExtractAPIKey(r); got != "secret-123" {
		t.Fatalf("got %q, want secret-123", got)
	}
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.Header.Set("Authorization", "Bearer tok-456")
	if got := ExtractAPIKey(r2); got != "tok-456" {
		t.Fatalf("got %q, want tok-456", got)
	}
}
