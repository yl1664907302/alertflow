package identity_test

import (
	"context"
	"testing"

	"github.com/yl1664907302/alertflow/backend/internal/application/identity"
	"github.com/yl1664907302/alertflow/backend/internal/infrastructure/memory"
)

func TestServiceBootstrapsAdminAndAuthenticates(t *testing.T) {
	ctx := context.Background()
	service := identity.NewService(memory.NewIdentityRepository())

	if err := service.EnsureDefaultAdmin(ctx); err != nil {
		t.Fatalf("EnsureDefaultAdmin() error = %v", err)
	}

	session, err := service.Login(ctx, "admin", "AlertFlow@123456")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if session.Token == "" {
		t.Fatal("session token should be generated")
	}
	if session.User.Username != "admin" || session.User.Role != identity.RoleAdmin {
		t.Fatalf("session user = %+v", session.User)
	}

	me, err := service.Authenticate(ctx, session.Token)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if me.Username != "admin" {
		t.Fatalf("authenticated username = %q", me.Username)
	}
}

func TestServiceManagesUsersAndGroups(t *testing.T) {
	ctx := context.Background()
	service := identity.NewService(memory.NewIdentityRepository())
	if err := service.EnsureDefaultAdmin(ctx); err != nil {
		t.Fatalf("EnsureDefaultAdmin() error = %v", err)
	}

	group, err := service.CreateGroup(ctx, identity.GroupInput{
		Name:        "ops",
		DisplayName: "运维组",
		Description: "负责基础设施告警",
	})
	if err != nil {
		t.Fatalf("CreateGroup() error = %v", err)
	}

	user, err := service.CreateUser(ctx, identity.UserInput{
		Username:    "zhangsan",
		DisplayName: "张三",
		Role:        identity.RoleViewer,
		Password:    "ChangeMe@123",
		GroupIDs:    []int64{group.ID},
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if len(user.Groups) != 1 || user.Groups[0].Name != "ops" {
		t.Fatalf("user groups = %+v", user.Groups)
	}

	if _, err := service.Login(ctx, "zhangsan", "ChangeMe@123"); err != nil {
		t.Fatalf("Login(new user) error = %v", err)
	}

	if _, err := service.SetUserEnabled(ctx, user.ID, false); err != nil {
		t.Fatalf("SetUserEnabled(false) error = %v", err)
	}
	if _, err := service.Login(ctx, "zhangsan", "ChangeMe@123"); err == nil {
		t.Fatal("disabled user login should fail")
	}

	if _, err := service.SetUserEnabled(ctx, user.ID, true); err != nil {
		t.Fatalf("SetUserEnabled(true) error = %v", err)
	}
	if err := service.ResetPassword(ctx, user.ID, "NewPass@123"); err != nil {
		t.Fatalf("ResetPassword() error = %v", err)
	}
	if _, err := service.Login(ctx, "zhangsan", "NewPass@123"); err != nil {
		t.Fatalf("Login(reset password) error = %v", err)
	}
}
