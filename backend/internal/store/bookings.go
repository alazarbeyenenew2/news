package store

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

// MaxBookingDays caps a single rental's length.
const MaxBookingDays = 60

// ServiceFeeRate is the platform fee applied to the rental subtotal.
const ServiceFeeRate = 0.05

var (
	ErrItemUnavailable = errors.New("item is not available for those dates")
	ErrBadTransition   = errors.New("that action isn't allowed for this booking")
	ErrBadDates        = errors.New("invalid rental dates")
)

const dateFmt = "2006-01-02"

// BookingInput is a customer's reservation request.
type BookingInput struct {
	ItemID string
	UserID string
	Start  string // YYYY-MM-DD
	End    string
}

// CreateBooking validates the dates and item, prices the rental server-side,
// rejects date clashes with live bookings, and stores a pending booking.
func (s *Store) CreateBooking(ctx context.Context, in BookingInput) (*domain.Booking, error) {
	start, err := time.Parse(dateFmt, in.Start)
	if err != nil {
		return nil, ErrBadDates
	}
	end, err := time.Parse(dateFmt, in.End)
	if err != nil {
		return nil, ErrBadDates
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if end.Before(start) || start.Before(today) {
		return nil, ErrBadDates
	}
	days := int(end.Sub(start).Hours()/24) + 1
	if days < 1 || days > MaxBookingDays {
		return nil, ErrBadDates
	}

	// Load the item: it must belong to an approved shop and be rentable.
	var shopID, status string
	var price, deposit *float64
	err = s.pool.QueryRow(ctx, `
		SELECT it.shop_id, it.status::text, it.price_per_day, it.deposit
		FROM items it JOIN shops sh ON sh.id = it.shop_id
		WHERE it.id=$1 AND sh.status='approved'`, in.ItemID).
		Scan(&shopID, &status, &price, &deposit)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if status == "hidden" || status == "repair" {
		return nil, ErrItemUnavailable
	}

	// Reject overlap with any live booking of the same item.
	var clashes int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM bookings
		WHERE item_id=$1 AND status IN ('pending','confirmed','picked_up')
		  AND start_date <= $3 AND end_date >= $2`,
		in.ItemID, start, end).Scan(&clashes); err != nil {
		return nil, err
	}
	if clashes > 0 {
		return nil, ErrItemUnavailable
	}

	rental := 0.0
	if price != nil {
		rental = *price * float64(days)
	}
	service := math.Round(rental * ServiceFeeRate)

	var id string
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO bookings (item_id, shop_id, user_id, start_date, end_date, rental_fee, deposit, service_fee, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'pending')
		RETURNING id`,
		in.ItemID, shopID, in.UserID, start, end, nf(rental), deposit, nf(service)).Scan(&id); err != nil {
		return nil, err
	}
	return s.getBookingForUser(ctx, id, in.UserID)
}

// booking column list + scan helper (shared by the list queries).
const bookingCols = `
	b.id, b.item_id, b.shop_id, b.start_date, b.end_date,
	b.rental_fee, b.deposit, b.service_fee, b.status, b.created_at,
	it.name, coalesce(it.currency,'ETB'),
	(SELECT url FROM item_photos p WHERE p.item_id = it.id ORDER BY sort, id LIMIT 1)`

func scanBooking(row pgx.Row, withShop, withCustomer bool) (*domain.Booking, error) {
	var b domain.Booking
	var start, end time.Time
	var photo *string
	dst := []any{
		&b.ID, &b.ItemID, &b.ShopID, &start, &end,
		&b.RentalFee, &b.Deposit, &b.ServiceFee, &b.Status, &b.CreatedAt,
		&b.ItemName, &b.Currency, &photo,
	}
	if withShop {
		dst = append(dst, &b.ShopName)
	}
	if withCustomer {
		dst = append(dst, &b.CustomerName, &b.CustomerHandle)
	}
	if err := row.Scan(dst...); err != nil {
		return nil, err
	}
	b.StartDate = start.Format(dateFmt)
	b.EndDate = end.Format(dateFmt)
	b.Days = int(end.Sub(start).Hours()/24) + 1
	if photo != nil {
		b.ItemPhoto = *photo
	}
	total := 0.0
	for _, v := range []*float64{b.RentalFee, b.Deposit, b.ServiceFee} {
		if v != nil {
			total += *v
		}
	}
	b.Total = &total
	return &b, nil
}

func (s *Store) getBookingForUser(ctx context.Context, id, userID string) (*domain.Booking, error) {
	q := `SELECT ` + bookingCols + `, sh.name
		FROM bookings b JOIN items it ON it.id=b.item_id JOIN shops sh ON sh.id=b.shop_id
		WHERE b.id=$1 AND b.user_id=$2`
	return scanBooking(s.pool.QueryRow(ctx, q, id, userID), true, false)
}

// ListCustomerBookings returns a customer's bookings, newest first.
func (s *Store) ListCustomerBookings(ctx context.Context, userID string) ([]domain.Booking, error) {
	q := `SELECT ` + bookingCols + `, sh.name
		FROM bookings b JOIN items it ON it.id=b.item_id JOIN shops sh ON sh.id=b.shop_id
		WHERE b.user_id=$1 ORDER BY b.created_at DESC`
	return s.queryBookings(ctx, q, true, false, userID)
}

// ListShopBookings returns a shop's incoming bookings, newest first.
func (s *Store) ListShopBookings(ctx context.Context, shopID string) ([]domain.Booking, error) {
	q := `SELECT ` + bookingCols + `,
		trim(coalesce(u.first_name,'') || ' ' || coalesce(u.last_name,'')), coalesce(u.username,'')
		FROM bookings b JOIN items it ON it.id=b.item_id JOIN app_users u ON u.id=b.user_id
		WHERE b.shop_id=$1 ORDER BY b.created_at DESC`
	return s.queryBookings(ctx, q, false, true, shopID)
}

func (s *Store) queryBookings(ctx context.Context, q string, withShop, withCustomer bool, arg string) ([]domain.Booking, error) {
	rows, err := s.pool.Query(ctx, q, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Booking{}
	for rows.Next() {
		b, err := scanBooking(rows, withShop, withCustomer)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

type bookingTransition struct{ from, to, itemStatus string }

var renterTransitions = map[string]bookingTransition{
	"confirm": {"pending", "confirmed", ""},
	"decline": {"pending", "cancelled", ""},
	"pickup":  {"confirmed", "picked_up", "rented"},
	"return":  {"picked_up", "returned", "available"},
}

// RenterBookingAction advances a booking the shop owns through its lifecycle,
// updating the item's availability where the transition requires it.
func (s *Store) RenterBookingAction(ctx context.Context, shopID, bookingID, action string) error {
	tr, ok := renterTransitions[action]
	if !ok {
		return ErrBadTransition
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var itemID, cur string
	err = tx.QueryRow(ctx,
		`SELECT item_id, status::text FROM bookings WHERE id=$1 AND shop_id=$2 FOR UPDATE`,
		bookingID, shopID).Scan(&itemID, &cur)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if cur != tr.from {
		return ErrBadTransition
	}
	if _, err := tx.Exec(ctx, `UPDATE bookings SET status=$2 WHERE id=$1`, bookingID, tr.to); err != nil {
		return err
	}
	if tr.itemStatus != "" {
		if _, err := tx.Exec(ctx,
			`UPDATE items SET status=$2, updated_at=now() WHERE id=$1`, itemID, tr.itemStatus); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// BookingParties returns the Telegram ids and display fields needed to notify
// the people involved in a booking.
type BookingParties struct {
	CustomerTelegramID int64
	OwnerTelegramID    int64
	CustomerName       string
	ItemName           string
	ShopName           string
	StartDate          string
	EndDate            string
}

func (s *Store) BookingParties(ctx context.Context, bookingID string) (*BookingParties, error) {
	var p BookingParties
	var start, end time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT u.telegram_id, sh.owner_telegram_id,
		       trim(coalesce(u.first_name,'') || ' ' || coalesce(u.last_name,'')),
		       it.name, sh.name, b.start_date, b.end_date
		FROM bookings b
		JOIN items it ON it.id = b.item_id
		JOIN shops sh ON sh.id = b.shop_id
		JOIN app_users u ON u.id = b.user_id
		WHERE b.id = $1`, bookingID).
		Scan(&p.CustomerTelegramID, &p.OwnerTelegramID, &p.CustomerName,
			&p.ItemName, &p.ShopName, &start, &end)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.StartDate = start.Format(dateFmt)
	p.EndDate = end.Format(dateFmt)
	return &p, nil
}

// CancelBooking lets a customer cancel their own booking before pickup.
func (s *Store) CancelBooking(ctx context.Context, userID, bookingID string) error {
	ct, err := s.pool.Exec(ctx,
		`UPDATE bookings SET status='cancelled'
		 WHERE id=$1 AND user_id=$2 AND status IN ('pending','confirmed')`, bookingID, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrBadTransition
	}
	return nil
}
