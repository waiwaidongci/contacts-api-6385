package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"contacts-api/internal/model"
)

var (
	// ErrNotFound is returned when a requested contact does not exist.
	ErrNotFound = errors.New("contact not found")
)

// ContactFilter contains list query filters.
type ContactFilter struct {
	Search string
	Tag    string
	Sort   string
	Page   int
	Size   int
}

// ContactRepository defines persistence operations for contacts.
type ContactRepository interface {
	Create(ctx context.Context, contact *model.Contact) error
	GetByID(ctx context.Context, id int64) (*model.Contact, error)
	Update(ctx context.Context, contact *model.Contact) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter ContactFilter) ([]model.Contact, int64, error)
}

type contactRepository struct {
	db *sql.DB
}

// NewContactRepository creates a SQLite-backed ContactRepository.
func NewContactRepository(db *sql.DB) ContactRepository {
	return &contactRepository{db: db}
}

const contactColumns = `id, name, phone, email, company, position, notes, tags, last_contacted_at, created_at, updated_at`

func (r *contactRepository) Create(ctx context.Context, contact *model.Contact) error {
	tags, err := model.MarshalTags(contact.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	contact.CreatedAt = time.Now().UTC()
	contact.UpdatedAt = contact.CreatedAt

	if contact.LastContactedAt == nil {
		now := contact.CreatedAt
		contact.LastContactedAt = &now
	} else {
		last := contact.LastContactedAt.UTC()
		contact.LastContactedAt = &last
	}

	result, err := r.db.ExecContext(ctx, `
		INSERT INTO contacts
			(name, phone, email, company, position, notes, tags, last_contacted_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		contact.Name,
		contact.Phone,
		contact.Email,
		contact.Company,
		contact.Position,
		contact.Notes,
		tags,
		contact.LastContactedAt.UTC().Format(time.RFC3339),
		contact.CreatedAt.UTC().Format(time.RFC3339),
		contact.UpdatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert contact: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("read last insert id: %w", err)
	}
	contact.ID = id
	return nil
}

func (r *contactRepository) GetByID(ctx context.Context, id int64) (*model.Contact, error) {
	row := r.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT %s FROM contacts WHERE id = ?`, contactColumns), id)
	contact, err := scanContact(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select contact: %w", err)
	}
	return contact, nil
}

func (r *contactRepository) Update(ctx context.Context, contact *model.Contact) error {
	tags, err := model.MarshalTags(contact.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	contact.UpdatedAt = time.Now().UTC()
	var lastContacted any
	if contact.LastContactedAt != nil {
		lastContacted = contact.LastContactedAt.UTC().Format(time.RFC3339)
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE contacts
		SET name = ?, phone = ?, email = ?, company = ?, position = ?, notes = ?, tags = ?,
			last_contacted_at = ?, updated_at = ?
		WHERE id = ?`,
		contact.Name,
		contact.Phone,
		contact.Email,
		contact.Company,
		contact.Position,
		contact.Notes,
		tags,
		lastContacted,
		contact.UpdatedAt.UTC().Format(time.RFC3339),
		contact.ID,
	)
	if err != nil {
		return fmt.Errorf("update contact: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected rows: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *contactRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM contacts WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete contact: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected rows: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *contactRepository) List(ctx context.Context, filter ContactFilter) ([]model.Contact, int64, error) {
	where, args := buildListWhere(filter)
	countQuery := `SELECT COUNT(*) FROM contacts` + where
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count contacts: %w", err)
	}

	order := "ORDER BY (last_contacted_at IS NULL OR last_contacted_at = '') ASC, last_contacted_at DESC, id DESC"
	if strings.EqualFold(filter.Sort, "created_at") {
		order = "ORDER BY created_at DESC, id DESC"
	}

	limit := filter.Size
	offset := (filter.Page - 1) * filter.Size
	query := fmt.Sprintf(`SELECT %s FROM contacts%s %s LIMIT ? OFFSET ?`, contactColumns, where, order)
	listArgs := append(append([]any{}, args...), limit, offset)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list contacts: %w", err)
	}
	defer rows.Close()

	contacts := make([]model.Contact, 0)
	for rows.Next() {
		contact, err := scanContact(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan contact row: %w", err)
		}
		contacts = append(contacts, *contact)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate contact rows: %w", err)
	}
	return contacts, total, nil
}

func buildListWhere(filter ContactFilter) (string, []any) {
	var clauses []string
	var args []any

	if search := strings.TrimSpace(filter.Search); search != "" {
		clauses = append(clauses, `(name LIKE ? OR phone LIKE ?)`)
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}

	if tag := strings.TrimSpace(filter.Tag); tag != "" {
		clauses = append(clauses, `EXISTS (
			SELECT 1 FROM json_each(contacts.tags)
			WHERE json_each.value = ?
		)`)
		args = append(args, tag)
	}

	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanContact(row rowScanner) (*model.Contact, error) {
	var contact model.Contact
	var tags string
	var lastContacted sql.NullString
	var createdAt string
	var updatedAt string

	if err := row.Scan(
		&contact.ID,
		&contact.Name,
		&contact.Phone,
		&contact.Email,
		&contact.Company,
		&contact.Position,
		&contact.Notes,
		&tags,
		&lastContacted,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, err
	}

	parsedTags, err := model.UnmarshalTags(tags)
	if err != nil {
		return nil, err
	}
	contact.Tags = parsedTags

	if lastContacted.Valid && lastContacted.String != "" {
		parsed, err := parseStoredTime(lastContacted.String)
		if err != nil {
			return nil, err
		}
		contact.LastContactedAt = &parsed
	}

	contact.CreatedAt, err = parseStoredTime(createdAt)
	if err != nil {
		return nil, err
	}
	contact.UpdatedAt, err = parseStoredTime(updatedAt)
	if err != nil {
		return nil, err
	}

	return &contact, nil
}

func parseStoredTime(raw string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, raw); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("parse time %q", raw)
}
