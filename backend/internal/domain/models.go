package domain

import "time"

// AppUser is a customer, created from their Telegram profile.
type AppUser struct {
	ID           string    `json:"id"`
	TelegramID   int64     `json:"telegram_id"`
	Username     string    `json:"username,omitempty"`
	FirstName    string    `json:"first_name,omitempty"`
	LastName     string    `json:"last_name,omitempty"`
	LanguageCode string    `json:"language_code,omitempty"`
	PhotoURL     string    `json:"photo_url,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// Admin is a platform administrator (web panel).
type Admin struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// Category is a clothing category (admin-managed).
type Category struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	NameAm string `json:"name_am,omitempty"`
	Slug   string `json:"slug"`
	Icon   string `json:"icon,omitempty"`
	Sort   int    `json:"sort"`
}

// Shop is a renter: a rental business or individual.
type Shop struct {
	ID              string    `json:"id"`
	OwnerTelegramID int64     `json:"owner_telegram_id"`
	Name            string    `json:"name"`
	OwnerName       string    `json:"owner_name,omitempty"`
	Phone           string    `json:"phone,omitempty"`
	Lat             *float64  `json:"lat,omitempty"`
	Lng             *float64  `json:"lng,omitempty"`
	Address         string    `json:"address,omitempty"`
	LogoURL         string    `json:"logo_url,omitempty"`
	BannerURL       string    `json:"banner_url,omitempty"`
	Rating          float64   `json:"rating"`
	RatingCount     int       `json:"rating_count"`
	Status          string    `json:"status"`
	Verified        bool      `json:"verified"`
	Photos          []string  `json:"photos,omitempty"` // gallery (shop_photos)
	CreatedAt       time.Time `json:"created_at"`
}

// Measurements are the fit dimensions of an item (centimetres).
type Measurements struct {
	Chest  *float64 `json:"chest,omitempty"`
	Waist  *float64 `json:"waist,omitempty"`
	Hips   *float64 `json:"hips,omitempty"`
	Length *float64 `json:"length,omitempty"`
}

// Item is a rentable clothing item.
type Item struct {
	ID           string        `json:"id"`
	ShopID       string        `json:"shop_id"`
	CategoryID   *string       `json:"category_id,omitempty"`
	Name         string        `json:"name"`
	NameAm       string        `json:"name_am,omitempty"`
	Description  string        `json:"description,omitempty"`
	Occasion     string        `json:"occasion,omitempty"`
	Color        string        `json:"color,omitempty"`
	Fabric       string        `json:"fabric,omitempty"`
	Condition    string        `json:"condition,omitempty"`
	Size         string        `json:"size,omitempty"`
	Measurements *Measurements `json:"measurements,omitempty"`
	PricePerDay  *float64      `json:"price_per_day,omitempty"`
	Deposit      *float64      `json:"deposit,omitempty"`
	Currency     string        `json:"currency"`
	Status       string        `json:"status"`
	Rating       float64       `json:"rating"`
	RatingCount  int           `json:"rating_count"`
	Featured     bool          `json:"featured"`
	EditCount    int           `json:"edit_count"`
	Photos       []string      `json:"photos,omitempty"`
	Shop         *Shop         `json:"shop,omitempty"`
	Category     *Category     `json:"category,omitempty"`
	Wishlisted   bool          `json:"wishlisted,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
}

// Booking is a rental reservation of an item by a customer.
type Booking struct {
	ID         string    `json:"id"`
	ItemID     string    `json:"item_id"`
	ShopID     string    `json:"shop_id"`
	UserID     string    `json:"user_id,omitempty"`
	StartDate  string    `json:"start_date"` // YYYY-MM-DD
	EndDate    string    `json:"end_date"`
	Days       int       `json:"days"`
	RentalFee  *float64  `json:"rental_fee,omitempty"`
	Deposit    *float64  `json:"deposit,omitempty"`
	ServiceFee *float64  `json:"service_fee,omitempty"`
	Total      *float64  `json:"total,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`

	// Display helpers populated by list queries.
	ItemName       string `json:"item_name,omitempty"`
	ItemPhoto      string `json:"item_photo,omitempty"`
	Currency       string `json:"currency,omitempty"`
	ShopName       string `json:"shop_name,omitempty"`
	CustomerName   string `json:"customer_name,omitempty"`
	CustomerHandle string `json:"customer_handle,omitempty"`
}

// Review is a rating + comment on an item.
type Review struct {
	ID         string    `json:"id"`
	ItemID     string    `json:"item_id,omitempty"`
	AuthorName string    `json:"author_name,omitempty"`
	Rating     int       `json:"rating"`
	Comment    string    `json:"comment,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// Banner is a home-screen campaign banner.
type Banner struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	ImageURL string `json:"image_url"`
	Link     string `json:"link,omitempty"`
	Sort     int    `json:"sort"`
}

// NearbyShop is a shop near the user, for the map view.
type NearbyShop struct {
	Shop      Shop    `json:"shop"`
	DistanceM float64 `json:"distance_m"`
	ItemCount int     `json:"item_count"`
}
