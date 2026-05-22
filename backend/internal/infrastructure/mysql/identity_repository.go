package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yl1664907302/alertflow/backend/internal/domain/identity"
)

type IdentityRepository struct {
	db *sql.DB
}

func NewIdentityRepository(db *sql.DB) *IdentityRepository {
	return &IdentityRepository{db: db}
}

func (r *IdentityRepository) CountUsers(ctx context.Context) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return count, nil
}

func (r *IdentityRepository) SaveUser(ctx context.Context, item identity.User) (identity.User, error) {
	if item.ID == 0 {
		result, err := r.db.ExecContext(ctx, `INSERT INTO users (username, display_name, role, password_hash, enabled) VALUES (?, ?, ?, ?, ?)`,
			item.Username,
			item.DisplayName,
			item.Role,
			item.PasswordHash,
			item.Enabled,
		)
		if err != nil {
			return identity.User{}, fmt.Errorf("create user %q: %w", item.Username, err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return identity.User{}, fmt.Errorf("create user %q last insert id: %w", item.Username, err)
		}
		item.ID = id
		return r.findUserByID(ctx, item.ID)
	}

	result, err := r.db.ExecContext(ctx, `UPDATE users
		SET username = ?, display_name = ?, role = ?, password_hash = COALESCE(NULLIF(?, ''), password_hash), enabled = ?
		WHERE id = ?`,
		item.Username,
		item.DisplayName,
		item.Role,
		item.PasswordHash,
		item.Enabled,
		item.ID,
	)
	if err != nil {
		return identity.User{}, fmt.Errorf("update user %d: %w", item.ID, err)
	}
	if affected, err := result.RowsAffected(); err != nil {
		return identity.User{}, fmt.Errorf("update user %d rows affected: %w", item.ID, err)
	} else if affected == 0 {
		return identity.User{}, fmt.Errorf("user not found")
	}
	return r.findUserByID(ctx, item.ID)
}

func (r *IdentityRepository) FindUserByUsername(ctx context.Context, username string) (identity.User, bool, error) {
	item, err := r.findUser(ctx, `SELECT id, username, display_name, role, password_hash, enabled, created_at, updated_at
		FROM users
		WHERE username = ?
		LIMIT 1`, username)
	if errors.Is(err, sql.ErrNoRows) {
		return identity.User{}, false, nil
	}
	if err != nil {
		return identity.User{}, false, fmt.Errorf("find user %q: %w", username, err)
	}
	return item, true, nil
}

func (r *IdentityRepository) FindUserByID(ctx context.Context, id int64) (identity.User, bool, error) {
	item, err := r.findUserByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return identity.User{}, false, nil
	}
	if err != nil {
		return identity.User{}, false, fmt.Errorf("find user %d: %w", id, err)
	}
	return item, true, nil
}

func (r *IdentityRepository) ListUsers(ctx context.Context) ([]identity.User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, username, display_name, role, password_hash, enabled, created_at, updated_at
		FROM users
		ORDER BY username ASC`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var items []identity.User
	for rows.Next() {
		item, err := scanIdentityUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	for index := range items {
		groups, err := r.userGroups(ctx, items[index].ID)
		if err != nil {
			return nil, err
		}
		items[index].Groups = groups
	}
	return items, nil
}

func (r *IdentityRepository) SaveGroup(ctx context.Context, item identity.Group) (identity.Group, error) {
	if item.ID == 0 {
		result, err := r.db.ExecContext(ctx, `INSERT INTO user_groups (name, display_name, description) VALUES (?, ?, ?)`,
			item.Name,
			item.DisplayName,
			item.Description,
		)
		if err != nil {
			return identity.Group{}, fmt.Errorf("create user group %q: %w", item.Name, err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return identity.Group{}, fmt.Errorf("create user group %q last insert id: %w", item.Name, err)
		}
		item.ID = id
		return r.findGroupByID(ctx, item.ID)
	}

	result, err := r.db.ExecContext(ctx, `UPDATE user_groups
		SET name = ?, display_name = ?, description = ?
		WHERE id = ?`,
		item.Name,
		item.DisplayName,
		item.Description,
		item.ID,
	)
	if err != nil {
		return identity.Group{}, fmt.Errorf("update user group %d: %w", item.ID, err)
	}
	if affected, err := result.RowsAffected(); err != nil {
		return identity.Group{}, fmt.Errorf("update user group %d rows affected: %w", item.ID, err)
	} else if affected == 0 {
		return identity.Group{}, fmt.Errorf("group not found")
	}
	return r.findGroupByID(ctx, item.ID)
}

func (r *IdentityRepository) FindGroupByID(ctx context.Context, id int64) (identity.Group, bool, error) {
	item, err := r.findGroupByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return identity.Group{}, false, nil
	}
	if err != nil {
		return identity.Group{}, false, fmt.Errorf("find user group %d: %w", id, err)
	}
	return item, true, nil
}

func (r *IdentityRepository) ListGroups(ctx context.Context) ([]identity.Group, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, display_name, description, created_at, updated_at
		FROM user_groups
		ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list user groups: %w", err)
	}
	defer rows.Close()

	var items []identity.Group
	for rows.Next() {
		item, err := scanIdentityGroup(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user group: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user groups: %w", err)
	}
	return items, nil
}

func (r *IdentityRepository) DeleteGroup(ctx context.Context, id int64) (bool, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM user_groups WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete user group %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete user group %d rows affected: %w", id, err)
	}
	return affected > 0, nil
}

func (r *IdentityRepository) SetUserGroupIDs(ctx context.Context, userID int64, groupIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin set user groups: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if _, err := tx.ExecContext(ctx, `DELETE FROM user_group_members WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("clear user groups for user %d: %w", userID, err)
	}
	for _, groupID := range uniquePositiveIDs(groupIDs) {
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_group_members (user_id, group_id) VALUES (?, ?)`, userID, groupID); err != nil {
			return fmt.Errorf("set user %d group %d: %w", userID, groupID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit set user groups: %w", err)
	}
	committed = true
	return nil
}

func (r *IdentityRepository) findUserByID(ctx context.Context, id int64) (identity.User, error) {
	return r.findUser(ctx, `SELECT id, username, display_name, role, password_hash, enabled, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1`, id)
}

func (r *IdentityRepository) findUser(ctx context.Context, query string, args ...any) (identity.User, error) {
	item, err := scanIdentityUser(r.db.QueryRowContext(ctx, query, args...))
	if err != nil {
		return identity.User{}, err
	}
	groups, err := r.userGroups(ctx, item.ID)
	if err != nil {
		return identity.User{}, err
	}
	item.Groups = groups
	return item, nil
}

func (r *IdentityRepository) findGroupByID(ctx context.Context, id int64) (identity.Group, error) {
	return scanIdentityGroup(r.db.QueryRowContext(ctx, `SELECT id, name, display_name, description, created_at, updated_at
		FROM user_groups
		WHERE id = ?
		LIMIT 1`, id))
}

func (r *IdentityRepository) userGroups(ctx context.Context, userID int64) ([]identity.Group, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT g.id, g.name, g.display_name, g.description, g.created_at, g.updated_at
		FROM user_groups g
		INNER JOIN user_group_members m ON m.group_id = g.id
		WHERE m.user_id = ?
		ORDER BY g.name ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list groups for user %d: %w", userID, err)
	}
	defer rows.Close()

	var items []identity.Group
	for rows.Next() {
		item, err := scanIdentityGroup(rows)
		if err != nil {
			return nil, fmt.Errorf("scan user group: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user groups: %w", err)
	}
	return items, nil
}

type identityUserScanner interface {
	Scan(dest ...any) error
}

func scanIdentityUser(scanner identityUserScanner) (identity.User, error) {
	var item identity.User
	if err := scanner.Scan(
		&item.ID,
		&item.Username,
		&item.DisplayName,
		&item.Role,
		&item.PasswordHash,
		&item.Enabled,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return identity.User{}, err
	}
	return item, nil
}

type identityGroupScanner interface {
	Scan(dest ...any) error
}

func scanIdentityGroup(scanner identityGroupScanner) (identity.Group, error) {
	var item identity.Group
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&item.DisplayName,
		&item.Description,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return identity.Group{}, err
	}
	return item, nil
}

func uniquePositiveIDs(ids []int64) []int64 {
	seen := map[int64]struct{}{}
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
}
