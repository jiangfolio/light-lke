package privceil

import (
	"testing"

	"github.com/jiangbyte/light-gozero/common/rbac"
	rolemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/role"
)

func TestAssertCanGrantDataScope(t *testing.T) {
	all := &rbac.DataScopeResult{All: true}
	if err := AssertCanGrantDataScope(all, rolemodel.DataScopeDept, rolemodel.DataScopeAll); err != nil {
		t.Fatalf("all scope can grant all: %v", err)
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{}, rolemodel.DataScopeDept, rolemodel.DataScopeAll); err == nil {
		t.Fatal("non-all cannot grant all")
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{SelfOnly: true}, rolemodel.DataScopeSelf, rolemodel.DataScopeDept); err == nil {
		t.Fatal("self-only cannot grant dept")
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{SelfOnly: true}, rolemodel.DataScopeSelf, rolemodel.DataScopeSelf); err != nil {
		t.Fatalf("self-only can grant self: %v", err)
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{OrgIds: []string{"1"}}, rolemodel.DataScopeDept, rolemodel.DataScopeDeptAndBelow); err == nil {
		t.Fatal("dept cannot grant dept_and_below")
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{OrgIds: []string{"1"}}, rolemodel.DataScopeDeptAndBelow, rolemodel.DataScopeDept); err != nil {
		t.Fatalf("dept_and_below can grant dept: %v", err)
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{OrgIds: []string{"1"}}, rolemodel.DataScopeCustom, rolemodel.DataScopeDept); err == nil {
		t.Fatal("custom-max cannot grant dept")
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{OrgIds: []string{"1"}}, rolemodel.DataScopeDept, rolemodel.DataScopeCustom); err != nil {
		t.Fatalf("dept can grant custom (orgs checked separately): %v", err)
	}
}

func TestAssertCanGrantScopeOrgs(t *testing.T) {
	scope := &rbac.DataScopeResult{OrgIds: []string{"10", "20"}}
	if err := AssertCanGrantScopeOrgs(scope, "10", []string{"10", "20"}); err != nil {
		t.Fatalf("subset ok: %v", err)
	}
	if err := AssertCanGrantScopeOrgs(scope, "10", []string{"10", "99"}); err == nil {
		t.Fatal("out-of-scope org must fail")
	}
	if err := AssertCanGrantScopeOrgs(&rbac.DataScopeResult{All: true}, "10", []string{"99"}); err != nil {
		t.Fatalf("all can grant any org: %v", err)
	}
}

func TestMaxDataScopeFromRoles(t *testing.T) {
	got := MaxDataScopeFromRoles([]rolemodel.SysRole{
		{DataScope: rolemodel.DataScopeSelf},
		{DataScope: rolemodel.DataScopeDeptAndBelow},
	})
	if got != rolemodel.DataScopeDeptAndBelow {
		t.Fatalf("want dept_and_below, got %d", got)
	}
	got = MaxDataScopeFromRoles([]rolemodel.SysRole{
		{DataScope: rolemodel.DataScopeCustom},
		{DataScope: rolemodel.DataScopeAll},
	})
	if got != rolemodel.DataScopeAll {
		t.Fatalf("want all, got %d", got)
	}
}

func TestIsProtectedRoleCode(t *testing.T) {
	if !IsProtectedRoleCode(CodeSuperAdmin) {
		t.Fatal("super_admin protected")
	}
	if IsProtectedRoleCode("sys_admin") {
		t.Fatal("sys_admin not protected in this round")
	}
}

func TestAssertCanGrantScopeOrgsSelfOnly(t *testing.T) {
	self := &rbac.DataScopeResult{SelfOnly: true}
	if err := AssertCanGrantScopeOrgs(self, "10", []string{"10"}); err != nil {
		t.Fatalf("self org ok: %v", err)
	}
	if err := AssertCanGrantScopeOrgs(self, "10", []string{"20"}); err == nil {
		t.Fatal("self cannot grant other org")
	}
}
