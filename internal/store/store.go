// Package store persiste usuários, sessões e faturas em SQLite.
//
// Todas as consultas usam parâmetros (sem concatenação de SQL) e todas as
// operações sobre faturas exigem o userID do dono, evitando acesso a dados de terceiros.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite" // driver SQLite em Go puro (sem CGO)
)

var (
	ErrNotFound  = errors.New("store: não encontrado")
	ErrEmailUsed = errors.New("store: e-mail já registado")
)

// Store é o acesso à base de dados.
type Store struct{ db *sql.DB }

type User struct {
	ID           int64
	Email        string
	Name         string
	PasswordHash string
}

type Invoice struct {
	ID          int64
	UserID      int64
	Number      string
	Client      string
	AmountCents int64
	MultaBP     int // multa moratória do contrato, em pontos-base (2% = 200)
	JurosBP     int // juros de mora ao mês do contrato, em pontos-base (1% = 100)
	IssueDate   time.Time
	DueDate     time.Time
	PaidAt      *time.Time
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  email         TEXT NOT NULL UNIQUE,
  name          TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  created_at    TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
  token_hash TEXT PRIMARY KEY,
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  csrf       TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_user ON sessions(user_id);
CREATE TABLE IF NOT EXISTS invoices (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  number       TEXT NOT NULL,
  client       TEXT NOT NULL,
  amount_cents INTEGER NOT NULL CHECK (amount_cents > 0),
  multa_bp     INTEGER NOT NULL DEFAULT 200 CHECK (multa_bp BETWEEN 0 AND 10000),
  juros_bp     INTEGER NOT NULL DEFAULT 100 CHECK (juros_bp BETWEEN 0 AND 10000),
  issue_date   TEXT NOT NULL,
  due_date     TEXT NOT NULL,
  paid_at      TEXT,
  created_at   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS invoices_user ON invoices(user_id, due_date);
`

// Open abre (ou cria) a base de dados. Use ":memory:" nos testes.
func Open(path string) (*Store, error) {
	dsn := path
	if path != ":memory:" {
		dsn = "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	} else {
		dsn = "file::memory:?_pragma=foreign_keys(1)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if path == ":memory:" {
		db.SetMaxOpenConns(1) // cada conexão em memória seria uma base distinta
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: criar esquema: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: migrar: %w", err)
	}
	return &Store{db: db}, nil
}

// migrate acrescenta colunas a bases criadas por versões anteriores.
func migrate(db *sql.DB) error {
	have := map[string]bool{}
	rows, err := db.Query(`SELECT name FROM pragma_table_info('invoices')`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		have[n] = true
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for col, ddl := range map[string]string{
		"multa_bp": `ALTER TABLE invoices ADD COLUMN multa_bp INTEGER NOT NULL DEFAULT 200`,
		"juros_bp": `ALTER TABLE invoices ADD COLUMN juros_bp INTEGER NOT NULL DEFAULT 100`,
	} {
		if !have[col] {
			if _, err := db.Exec(ddl); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) Close() error { return s.db.Close() }

// Ping verifica a ligação (usado no /healthz).
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

const dateLayout = "2006-01-02"

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// ---------- usuários ----------

func (s *Store) CreateUser(ctx context.Context, email, name, passwordHash string) (int64, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users(email, name, password_hash, created_at) VALUES(?,?,?,?)`,
		email, name, passwordHash, now())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrEmailUsed
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var u User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, name, password_hash FROM users WHERE email = ?`, email).
		Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// ---------- sessões ----------

func hashToken(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// CreateSession devolve o token em claro (vai no cookie); só o hash fica na BD.
func (s *Store) CreateSession(ctx context.Context, userID int64, ttl time.Duration) (token string, err error) {
	token, err = randomToken()
	if err != nil {
		return "", err
	}
	csrf, err := randomToken()
	if err != nil {
		return "", err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO sessions(token_hash, user_id, csrf, expires_at) VALUES(?,?,?,?)`,
		hashToken(token), userID, csrf, time.Now().Add(ttl).UTC().Format(time.RFC3339))
	return token, err
}

// Session é o contexto autenticado de um pedido.
type Session struct {
	User User
	CSRF string
}

func (s *Store) SessionByToken(ctx context.Context, token string) (*Session, error) {
	var sess Session
	var exp string
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.email, u.name, s.csrf, s.expires_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ?`, hashToken(token)).
		Scan(&sess.User.ID, &sess.User.Email, &sess.User.Name, &sess.CSRF, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t, perr := time.Parse(time.RFC3339, exp)
	if perr != nil || time.Now().After(t) {
		_ = s.DeleteSession(ctx, token)
		return nil, ErrNotFound
	}
	return &sess, nil
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hashToken(token))
	return err
}

// PurgeExpiredSessions remove sessões vencidas.
func (s *Store) PurgeExpiredSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, now())
	return err
}

// ---------- faturas ----------

func (s *Store) CreateInvoice(ctx context.Context, inv Invoice) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO invoices(user_id, number, client, amount_cents, multa_bp, juros_bp, issue_date, due_date, created_at)
		VALUES(?,?,?,?,?,?,?,?,?)`,
		inv.UserID, inv.Number, inv.Client, inv.AmountCents, inv.MultaBP, inv.JurosBP,
		inv.IssueDate.Format(dateLayout), inv.DueDate.Format(dateLayout), now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func scanInvoice(sc interface{ Scan(...any) error }) (Invoice, error) {
	var inv Invoice
	var issue, due string
	var paid sql.NullString
	if err := sc.Scan(&inv.ID, &inv.UserID, &inv.Number, &inv.Client, &inv.AmountCents, &inv.MultaBP, &inv.JurosBP, &issue, &due, &paid); err != nil {
		return inv, err
	}
	var err error
	if inv.IssueDate, err = time.Parse(dateLayout, issue); err != nil {
		return inv, err
	}
	if inv.DueDate, err = time.Parse(dateLayout, due); err != nil {
		return inv, err
	}
	if paid.Valid {
		t, err := time.Parse(dateLayout, paid.String)
		if err != nil {
			return inv, err
		}
		inv.PaidAt = &t
	}
	return inv, nil
}

const invCols = `id, user_id, number, client, amount_cents, multa_bp, juros_bp, issue_date, due_date, paid_at`

// ListInvoices devolve as faturas do usuário, a mais antiga em atraso primeiro.
func (s *Store) ListInvoices(ctx context.Context, userID int64) ([]Invoice, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+invCols+` FROM invoices WHERE user_id = ? ORDER BY (paid_at IS NOT NULL), due_date, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invoice
	for rows.Next() {
		inv, err := scanInvoice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

// GetInvoice só devolve a fatura se pertencer a userID.
func (s *Store) GetInvoice(ctx context.Context, userID, id int64) (*Invoice, error) {
	inv, err := scanInvoice(s.db.QueryRowContext(ctx,
		`SELECT `+invCols+` FROM invoices WHERE id = ? AND user_id = ?`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (s *Store) MarkPaid(ctx context.Context, userID, id int64, on time.Time) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE invoices SET paid_at = ? WHERE id = ? AND user_id = ?`, on.Format(dateLayout), id, userID)
	return affected(res, err)
}

func (s *Store) DeleteInvoice(ctx context.Context, userID, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM invoices WHERE id = ? AND user_id = ?`, id, userID)
	return affected(res, err)
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
