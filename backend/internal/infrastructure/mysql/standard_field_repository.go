package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/yl1664907302/alertflow/backend/internal/domain/standardfield"
)

type StandardFieldRepository struct {
	db *sql.DB
}

func NewStandardFieldRepository(db *sql.DB) *StandardFieldRepository {
	return &StandardFieldRepository{db: db}
}

func (r *StandardFieldRepository) List(ctx context.Context) ([]standardfield.Field, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT field_key, display_name, data_type, required, builtin, system_field, description, sort_order
		FROM standard_fields
		WHERE enabled = 1
		ORDER BY sort_order ASC, field_key ASC`)
	if err != nil {
		return nil, fmt.Errorf("list standard fields: %w", err)
	}
	defer rows.Close()

	fields := []standardfield.Field{}
	for rows.Next() {
		var field standardfield.Field
		if err := rows.Scan(&field.Key, &field.DisplayName, &field.DataType, &field.Required, &field.Builtin, &field.System, &field.Description, &field.SortOrder); err != nil {
			return nil, fmt.Errorf("scan standard field: %w", err)
		}
		fields = append(fields, field)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate standard fields: %w", err)
	}
	return fields, nil
}

func (r *StandardFieldRepository) Create(ctx context.Context, field standardfield.Field) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO standard_fields (field_key, display_name, data_type, required, builtin, system_field, description, sort_order)
		SELECT ?, ?, ?, ?, ?, ?, ?, COALESCE(MAX(sort_order), 0) + 10 FROM standard_fields
		ON DUPLICATE KEY UPDATE
			display_name = VALUES(display_name),
			data_type = VALUES(data_type),
			required = VALUES(required),
			builtin = VALUES(builtin),
			system_field = VALUES(system_field),
			description = VALUES(description),
			enabled = 1`,
		field.Key, field.DisplayName, field.DataType, field.Required, field.Builtin, field.System, field.Description)
	if err != nil {
		return fmt.Errorf("create standard field: %w", err)
	}
	return nil
}

func (r *StandardFieldRepository) Update(ctx context.Context, fieldKey string, field standardfield.Field) error {
	result, err := r.db.ExecContext(ctx, `UPDATE standard_fields SET display_name = ?, data_type = ?, required = ?, description = ? WHERE field_key = ? AND builtin = 0`,
		field.DisplayName, field.DataType, field.Required, field.Description, fieldKey)
	if err != nil {
		return fmt.Errorf("update standard field: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("standard field not found or is builtin: %q", fieldKey)
	}
	return nil
}

func (r *StandardFieldRepository) Delete(ctx context.Context, fieldKey string) error {
	result, err := r.db.ExecContext(ctx, `UPDATE standard_fields SET enabled = 0 WHERE field_key = ? AND builtin = 0`, fieldKey)
	if err != nil {
		return fmt.Errorf("delete standard field: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("standard field not found or is builtin: %q", fieldKey)
	}
	return nil
}
