// Package db stores payments in PostgreSQL.
package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/model"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment"
)

const columns = `id::text, order_id::text, user_id::text, amount::float8, currency,
	method::text, status::text, COALESCE(transaction_ref, ''), created_at, updated_at`

// The database names, in the order of the protobuf values.
var (
	methods  = []string{"", "orange_money", "mtn_momo", "wave", "visa", "mastercard"}
	statuses = []string{"", "initiated", "processing", "completed", "failed", "refunded"}
)

// Postgres implements payment.Store.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres opens the connection pool and checks that the database answers.
func NewPostgres(databaseURL string) (*Postgres, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

// Close closes the connection pool.
func (s *Postgres) Close() { s.pool.Close() }

// Ping checks that the database answers.
func (s *Postgres) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// Begin implements payment.Store. The unique index one_active_payment_per_order
// decides between simultaneous attempts.
func (s *Postgres) Begin(ctx context.Context, p *model.Payment) (*model.Payment, bool, error) {
	if int(p.Method) <= 0 || int(p.Method) >= len(methods) {
		return nil, false, fmt.Errorf("unknown payment method %d", p.Method)
	}
	// A few turns: the active payment may be refused between the two queries.
	for i := 0; i < 3; i++ {
		created, err := scan(s.pool.QueryRow(ctx,
			`INSERT INTO payments.payments (id, order_id, user_id, amount, currency, method, status)
			 VALUES ($1, $2, $3, $4, $5, $6, 'processing')
			 ON CONFLICT (order_id) WHERE status IN ('initiated', 'processing', 'completed') DO NOTHING
			 RETURNING `+columns,
			p.ID, p.OrderID, p.UserID, p.Amount, p.Currency, methods[p.Method]))
		if !errors.Is(err, payment.ErrNotFound) {
			return created, err == nil, err
		}
		active, err := scan(s.pool.QueryRow(ctx,
			`SELECT `+columns+` FROM payments.payments
			 WHERE order_id = $1 AND status IN ('initiated', 'processing', 'completed')`, p.OrderID))
		if !errors.Is(err, payment.ErrNotFound) {
			return active, false, err
		}
	}
	return nil, false, errors.New("order is being paid by another request")
}

// Finish implements payment.Store.
func (s *Postgres) Finish(ctx context.Context, id string, status model.PaymentStatus, ref string) (*model.Payment, error) {
	return scan(s.pool.QueryRow(ctx,
		`UPDATE payments.payments SET status = $2, transaction_ref = $3, updated_at = NOW()
		 WHERE id = $1 RETURNING `+columns, id, statuses[status], ref))
}

// Get implements payment.Store.
func (s *Postgres) Get(ctx context.Context, id string) (*model.Payment, error) {
	if uuid.Validate(id) != nil {
		return nil, payment.ErrNotFound
	}
	return scan(s.pool.QueryRow(ctx, `SELECT `+columns+` FROM payments.payments WHERE id = $1`, id))
}

// List implements payment.Store.
func (s *Postgres) List(ctx context.Context, f payment.Filter) ([]*model.Payment, payment.Totals, error) {
	const where = ` FROM payments.payments
		WHERE ($1::uuid IS NULL OR user_id = $1) AND ($2::text IS NULL OR status::text = $2)`
	var user, status *string
	if f.UserID != "" {
		user = &f.UserID
	}
	if f.Status > 0 && int(f.Status) < len(statuses) {
		status = &statuses[f.Status]
	}

	var totals payment.Totals
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(amount), 0)::float8`+where, user, status).
		Scan(&totals.Count, &totals.Amount); err != nil {
		return nil, payment.Totals{}, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+columns+where+` ORDER BY created_at DESC, id LIMIT $3 OFFSET $4`,
		user, status, f.Limit, (f.Page-1)*f.Limit)
	if err != nil {
		return nil, payment.Totals{}, err
	}
	defer rows.Close()

	var payments []*model.Payment
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, payment.Totals{}, err
		}
		payments = append(payments, p)
	}
	return payments, totals, rows.Err()
}

// Refund implements payment.Store. The row stays locked while giveBack runs.
func (s *Postgres) Refund(ctx context.Context, id, reason string, giveBack func(*model.Payment) error) (*model.Payment, error) {
	if uuid.Validate(id) != nil {
		return nil, payment.ErrNotFound
	}
	var refunded *model.Payment
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		current, err := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM payments.payments WHERE id = $1 FOR UPDATE`, id))
		if err != nil {
			return err
		}
		if current.Status == model.Refunded {
			refunded = current
			return nil
		}
		if current.Status != model.Completed {
			return payment.ErrNotRefundable
		}
		if err := giveBack(current); err != nil {
			return err
		}
		refunded, err = scan(tx.QueryRow(ctx,
			`UPDATE payments.payments SET status = 'refunded', refund_reason = NULLIF($2, ''), updated_at = NOW()
			 WHERE id = $1 RETURNING `+columns, id, reason))
		return err
	})
	if err != nil {
		return nil, err
	}
	return refunded, nil
}

func scan(row pgx.Row) (*model.Payment, error) {
	var p model.Payment
	var method, status string
	err := row.Scan(&p.ID, &p.OrderID, &p.UserID, &p.Amount, &p.Currency,
		&method, &status, &p.TransactionRef, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, payment.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Method = model.PaymentMethod(indexOf(methods, method))
	p.Status = model.PaymentStatus(indexOf(statuses, status))
	return &p, nil
}

func indexOf(names []string, name string) int {
	for i, n := range names {
		if n == name {
			return i
		}
	}
	return 0
}
