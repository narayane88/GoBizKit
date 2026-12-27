package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/narayane88/GoBizKit/config"
)

// SQLDialect controls placeholder style for generic database/sql persistence.
type SQLDialect string

const (
	DialectPostgres SQLDialect = "postgres" // $1, $2
	DialectQuestion SQLDialect = "question" // ?, ? (SQLite, MySQL)
)

// SQLStore persists GoBizKit settings in a single key-value table using Go's
// standard database/sql package (zero external SQL driver dependencies).
type SQLStore struct {
	db      *sql.DB
	table   string
	rowKey  string
	dialect SQLDialect
	key     []byte
}

// SQLOptions configures SQLStore.
type SQLOptions struct {
	Table            string     // default: "gobizkit_settings"
	RowKey           string     // default: "default" (override for multi-tenant apps)
	Dialect          SQLDialect // default: DialectQuestion
	EncryptionSecret string     // optional passphrase for AES-256-GCM secret encryption
}

// NewSQLStore creates a database/sql backed Store.
func NewSQLStore(db *sql.DB, opts ...SQLOptions) *SQLStore {
	var o SQLOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Table == "" {
		o.Table = "gobizkit_settings"
	}
	if o.RowKey == "" {
		o.RowKey = "default"
	}
	if o.Dialect == "" {
		o.Dialect = DialectQuestion
	}
	var key []byte
	if o.EncryptionSecret != "" {
		key = DeriveKey(o.EncryptionSecret)
	}
	return &SQLStore{
		db:      db,
		table:   sanitizeIdent(o.Table),
		rowKey:  o.RowKey,
		dialect: o.Dialect,
		key:     key,
	}
}

// EnsureSchema creates the settings table if it does not already exist.
func (s *SQLStore) EnsureSchema(ctx context.Context) error {
	query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		id VARCHAR(128) PRIMARY KEY,
		payload TEXT NOT NULL,
		updated_at TIMESTAMP NOT NULL
	)`, s.table)
	_, err := s.db.ExecContext(ctx, query)
	return err
}

// Load retrieves and decrypts settings for the configured RowKey.
func (s *SQLStore) Load(ctx context.Context) (*config.Settings, error) {
	query := fmt.Sprintf("SELECT payload FROM %s WHERE id = %s", s.table, s.ph(1))
	var payload string
	err := s.db.QueryRowContext(ctx, query, s.rowKey).Scan(&payload)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return config.DefaultSettings(), nil
		}
		return nil, fmt.Errorf("sqlstore: load: %w", err)
	}
	cfg := config.DefaultSettings()
	if err := json.Unmarshal([]byte(payload), cfg); err != nil {
		return nil, fmt.Errorf("sqlstore: unmarshal: %w", err)
	}
	if err := decryptSettings(cfg, s.key); err != nil {
		return nil, err
	}
	cfg.Normalize()
	return cfg, nil
}

// Save encrypts secrets and upserts settings for the configured RowKey.
func (s *SQLStore) Save(ctx context.Context, cfg *config.Settings) error {
	cp := cfg.Clone()
	cp.Normalize()
	now := time.Now().UTC()
	cp.UpdatedAt = now
	if err := encryptSettings(cp, s.key); err != nil {
		return err
	}
	data, err := json.Marshal(cp)
	if err != nil {
		return fmt.Errorf("sqlstore: marshal: %w", err)
	}

	upd := fmt.Sprintf("UPDATE %s SET payload = %s, updated_at = %s WHERE id = %s",
		s.table, s.ph(1), s.ph(2), s.ph(3))
	res, err := s.db.ExecContext(ctx, upd, string(data), now, s.rowKey)
	if err != nil {
		return fmt.Errorf("sqlstore: update: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows > 0 {
		return nil
	}
	ins := fmt.Sprintf("INSERT INTO %s (id, payload, updated_at) VALUES (%s, %s, %s)",
		s.table, s.ph(1), s.ph(2), s.ph(3))
	if _, err := s.db.ExecContext(ctx, ins, s.rowKey, string(data), now); err != nil {
		return fmt.Errorf("sqlstore: insert: %w", err)
	}
	return nil
}

func (s *SQLStore) ph(index int) string {
	if s.dialect == DialectPostgres {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

func sanitizeIdent(name string) string {
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "gobizkit_settings"
	}
	return b.String()
}
