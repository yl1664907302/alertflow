package mysql_test

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/yl1664907302/alertflow/backend/internal/domain/identity"
	mysqlrepo "github.com/yl1664907302/alertflow/backend/internal/infrastructure/mysql"
)

func TestIdentityRepositoryFindUserHydratesGroups(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewIdentityRepository(db)

	now := time.Date(2026, 5, 22, 10, 0, 0, 0, time.UTC)
	userRows := sqlmock.NewRows([]string{"id", "username", "display_name", "role", "password_hash", "enabled", "created_at", "updated_at"}).
		AddRow(7, "lisi", "李四", identity.RoleViewer, "hash", true, now, now)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, username, display_name, role, password_hash, enabled, created_at, updated_at
		FROM users
		WHERE username = ?
		LIMIT 1`)).
		WithArgs("lisi").
		WillReturnRows(userRows)

	groupRows := sqlmock.NewRows([]string{"id", "name", "display_name", "description", "created_at", "updated_at"}).
		AddRow(3, "ops", "运维组", "基础设施告警", now, now)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT g.id, g.name, g.display_name, g.description, g.created_at, g.updated_at
		FROM user_groups g
		INNER JOIN user_group_members m ON m.group_id = g.id
		WHERE m.user_id = ?
		ORDER BY g.name ASC`)).
		WithArgs(int64(7)).
		WillReturnRows(groupRows)

	item, exists, err := repo.FindUserByUsername(context.Background(), "lisi")
	if err != nil {
		t.Fatalf("FindUserByUsername() error = %v", err)
	}
	if !exists {
		t.Fatal("FindUserByUsername() exists = false, want true")
	}
	if item.Username != "lisi" || len(item.Groups) != 1 || item.Groups[0].Name != "ops" {
		t.Fatalf("user = %+v", item)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestIdentityRepositorySetUserGroupIDsReplacesMemberships(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()
	repo := mysqlrepo.NewIdentityRepository(db)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM user_group_members WHERE user_id = ?`)).
		WithArgs(int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO user_group_members (user_id, group_id) VALUES (?, ?)`)).
		WithArgs(int64(7), int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO user_group_members (user_id, group_id) VALUES (?, ?)`)).
		WithArgs(int64(7), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := repo.SetUserGroupIDs(context.Background(), 7, []int64{3, 3, 5}); err != nil {
		t.Fatalf("SetUserGroupIDs() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
