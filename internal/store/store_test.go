package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func mkUser(t *testing.T, s *Store, email string) int64 {
	t.Helper()
	id, err := s.CreateUser(context.Background(), email, "Nome", "hash")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func d(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func TestCreateUserDuplicateEmailCaseInsensitive(t *testing.T) {
	s := newStore(t)
	mkUser(t, s, "Ana@Example.com")
	_, err := s.CreateUser(context.Background(), " ana@example.COM ", "Outra", "h")
	if !errors.Is(err, ErrEmailUsed) {
		t.Fatalf("esperava ErrEmailUsed, got %v", err)
	}
	u, err := s.UserByEmail(context.Background(), "ANA@example.com")
	if err != nil || u.Email != "ana@example.com" {
		t.Fatalf("got %+v, %v", u, err)
	}
}

func TestSessionLifecycle(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	uid := mkUser(t, s, "a@b.pt")
	tok, err := s.CreateSession(ctx, uid, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := s.SessionByToken(ctx, tok)
	if err != nil || sess.User.ID != uid || sess.CSRF == "" {
		t.Fatalf("sessão inválida: %+v, %v", sess, err)
	}
	if _, err := s.SessionByToken(ctx, "token-falso"); !errors.Is(err, ErrNotFound) {
		t.Errorf("token falso devia dar ErrNotFound, got %v", err)
	}
	if err := s.DeleteSession(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionByToken(ctx, tok); !errors.Is(err, ErrNotFound) {
		t.Errorf("sessão apagada devia dar ErrNotFound, got %v", err)
	}
}

func TestExpiredSessionRejected(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	uid := mkUser(t, s, "a@b.pt")
	tok, _ := s.CreateSession(ctx, uid, -time.Minute)
	if _, err := s.SessionByToken(ctx, tok); !errors.Is(err, ErrNotFound) {
		t.Errorf("sessão expirada devia ser rejeitada, got %v", err)
	}
}

func TestTokenStoredHashedOnly(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	uid := mkUser(t, s, "a@b.pt")
	tok, _ := s.CreateSession(ctx, uid, time.Hour)
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token_hash = ?`, tok).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Error("o token em claro não deve ser guardado na base de dados")
	}
}

func TestInvoiceCRUDAndOwnership(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	a, b := mkUser(t, s, "a@x.pt"), mkUser(t, s, "b@x.pt")
	id, err := s.CreateInvoice(ctx, Invoice{UserID: a, Number: "FT 1", Client: "ACME", AmountCents: 12345,
		IssueDate: d("2026-01-01"), DueDate: d("2026-01-31")})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetInvoice(ctx, a, id)
	if err != nil || got.AmountCents != 12345 || got.PaidAt != nil || !got.DueDate.Equal(d("2026-01-31")) {
		t.Fatalf("got %+v, %v", got, err)
	}
	// o utilizador b não pode ver, pagar nem apagar a fatura de a
	if _, err := s.GetInvoice(ctx, b, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetInvoice cross-user: %v", err)
	}
	if err := s.MarkPaid(ctx, b, id, d("2026-02-01")); !errors.Is(err, ErrNotFound) {
		t.Errorf("MarkPaid cross-user: %v", err)
	}
	if err := s.DeleteInvoice(ctx, b, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteInvoice cross-user: %v", err)
	}
	if list, _ := s.ListInvoices(ctx, b); len(list) != 0 {
		t.Errorf("b não devia ver faturas de a: %v", list)
	}
	if err := s.MarkPaid(ctx, a, id, d("2026-02-01")); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetInvoice(ctx, a, id)
	if got.PaidAt == nil || !got.PaidAt.Equal(d("2026-02-01")) {
		t.Errorf("PaidAt: %+v", got.PaidAt)
	}
	if err := s.DeleteInvoice(ctx, a, id); err != nil {
		t.Fatal(err)
	}
}

func TestInvoiceRejectsNonPositiveAmount(t *testing.T) {
	s := newStore(t)
	uid := mkUser(t, s, "a@x.pt")
	_, err := s.CreateInvoice(context.Background(), Invoice{UserID: uid, Number: "1", Client: "c", AmountCents: 0,
		IssueDate: d("2026-01-01"), DueDate: d("2026-01-31")})
	if err == nil {
		t.Error("esperava erro para montante 0")
	}
}

func TestListInvoicesOrderUnpaidFirstByDue(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	uid := mkUser(t, s, "a@x.pt")
	mk := func(num, due string) int64 {
		id, err := s.CreateInvoice(ctx, Invoice{UserID: uid, Number: num, Client: "c", AmountCents: 100,
			IssueDate: d("2026-01-01"), DueDate: d(due)})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	late := mk("late", "2026-02-01")
	early := mk("early", "2026-01-10")
	paid := mk("paid", "2026-01-05")
	_ = s.MarkPaid(ctx, uid, paid, d("2026-01-06"))
	list, _ := s.ListInvoices(ctx, uid)
	if len(list) != 3 || list[0].ID != early || list[1].ID != late || list[2].ID != paid {
		t.Errorf("ordem inesperada: %+v", list)
	}
}

func TestDeleteUserCascades(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	uid := mkUser(t, s, "a@x.pt")
	_, _ = s.CreateInvoice(ctx, Invoice{UserID: uid, Number: "1", Client: "c", AmountCents: 1,
		IssueDate: d("2026-01-01"), DueDate: d("2026-01-31")})
	if _, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, uid); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM invoices`).Scan(&n)
	if n != 0 {
		t.Error("foreign keys devem estar ativas (ON DELETE CASCADE)")
	}
}
