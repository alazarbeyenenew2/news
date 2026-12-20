package domain

import "time"

type AppUser struct {
	ID           string    `json:"id"`
	TelegramID   int64     `json:"telegram_id"`
	Username     string    `json:"username,omitempty"`
	FirstName    string    `json:"first_name,omitempty"`
	LastName     string    `json:"last_name,omitempty"`
	LanguageCode string    `json:"language_code,omitempty"`
	PhotoURL     string    `json:"photo_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Admin struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// OpeningHours maps weekday keys (mon..sun) to open/close times "HH:MM".
type OpeningHours map[string]DayHours

type DayHours struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

type Pharmacy struct {
	ID                 string        `json:"id"`
	OwnerTelegramID    int64         `json:"owner_telegram_id"`
	Name               string        `json:"name"`
	OwnerName          string        `json:"owner_name,omitempty"`
	Phone              string        `json:"phone,omitempty"`
	LicenseNumber      string        `json:"license_number,omitempty"`
	LicensePhotoURL    string        `json:"license_photo_url,omitempty"`
	StorefrontPhotoURL string        `json:"storefront_photo_url,omitempty"`
	Lat                *float64      `json:"lat,omitempty"`
	Lng                *float64      `json:"lng,omitempty"`
	Address            string        `json:"address,omitempty"`
	OpeningHours       OpeningHours  `json:"opening_hours,omitempty"`
	Status             string        `json:"status"`
	RejectionReason    string        `json:"rejection_reason,omitempty"`
	IsListed           bool          `json:"is_listed"`
	Flagged            bool          `json:"flagged"`
	CreatedAt          time.Time     `json:"created_at"`
	Subscription       *Subscription `json:"subscription,omitempty"`
}

type Medicine struct {
	ID            string `json:"id"`
	GenericName   string `json:"generic_name"`
	GenericNameAm string `json:"generic_name_am,omitempty"`
	BrandName     string `json:"brand_name,omitempty"`
	BrandNameAm   string `json:"brand_name_am,omitempty"`
	Form          string `json:"form,omitempty"`
	Strength      string `json:"strength,omitempty"`
}

type Product struct {
	ID         string    `json:"id"`
	PharmacyID string    `json:"pharmacy_id"`
	MedicineID *string   `json:"medicine_id,omitempty"`
	Medicine   *Medicine `json:"medicine,omitempty"`
	CustomName string    `json:"custom_name,omitempty"`
	Price      *float64  `json:"price,omitempty"`
	Currency   string    `json:"currency"`
	PhotoURL   string    `json:"photo_url,omitempty"`
	IsActive   bool      `json:"is_active"`
	AutoHidden bool      `json:"auto_hidden"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// SearchResult is a product offered by a nearby pharmacy, with distance.
type SearchResult struct {
	Product   Product  `json:"product"`
	Pharmacy  Pharmacy `json:"pharmacy"`
	DistanceM float64  `json:"distance_m"`
	IsOpen    bool     `json:"is_open"`
}

// NearbyPharmacy is a listed pharmacy near the user, shown as a map pin for
// context (independent of any specific medicine).
type NearbyPharmacy struct {
	Pharmacy     Pharmacy `json:"pharmacy"`
	DistanceM    float64  `json:"distance_m"`
	IsOpen       bool     `json:"is_open"`
	ProductCount int      `json:"product_count"`
}

type Subscription struct {
	ID               string     `json:"id"`
	PharmacyID       string     `json:"pharmacy_id"`
	Status           string     `json:"status"`
	TrialEndsAt      *time.Time `json:"trial_ends_at,omitempty"`
	CurrentPeriodEnd *time.Time `json:"current_period_end,omitempty"`
	GraceUntil       *time.Time `json:"grace_until,omitempty"`
}

type Payment struct {
	ID          string     `json:"id"`
	PharmacyID  string     `json:"pharmacy_id"`
	Provider    string     `json:"provider"`
	ProviderRef string     `json:"provider_ref,omitempty"`
	Amount      float64    `json:"amount"`
	Currency    string     `json:"currency"`
	Status      string     `json:"status"`
	PeriodStart *time.Time `json:"period_start,omitempty"`
	PeriodEnd   *time.Time `json:"period_end,omitempty"`
	ReceiptURL  string     `json:"receipt_url,omitempty"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Verification struct {
	ID          string     `json:"id"`
	ProductID   string     `json:"product_id"`
	Status      string     `json:"status"`
	ReportCount int        `json:"report_count"`
	OpenedAt    time.Time  `json:"opened_at"`
	DeadlineAt  time.Time  `json:"deadline_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}
