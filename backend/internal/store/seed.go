package store

import (
	"context"
	"encoding/json"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// SeededShop is returned from SeedSampleData for logging/credential display.
type SeededShop struct {
	Name  string
	Email string
}

type seedCat struct{ name, nameAm, slug, icon string }

var seedCategories = []seedCat{
	{"Habesha Kemis", "የሐበሻ ቀሚስ", "habesha-kemis", "👗"},
	{"Wedding Dresses", "የሰርግ ቀሚስ", "wedding", "💍"},
	{"Suits & Tuxedos", "ልብስ", "suits", "🤵"},
	{"Evening Dresses", "የምሽት ቀሚስ", "evening", "✨"},
	{"Traditional Men", "ባህላዊ የወንድ", "traditional-men", "🧥"},
	{"Netela & Gabi", "ነጠላ እና ጋቢ", "netela", "🧣"},
	{"Graduation", "የምረቃ", "graduation", "🎓"},
	{"Accessories", "ጌጣጌጥ", "accessories", "👜"},
}

// Fashion photo sets (Unsplash CDN). The storefront falls back to a styled
// placeholder if a URL fails to load.
func img(id string) string {
	return "https://images.unsplash.com/photo-" + id + "?auto=format&fit=crop&w=900&q=70"
}

var photoSets = map[string][]string{
	"habesha-kemis":   {img("1583391733956-6c78276477e2"), img("1566174053879-31528523f8ae"), img("1596993100471-c3905dafa78e")},
	"wedding":         {img("1594552072238-b8a33785b261"), img("1519741497674-611481863552"), img("1595777457583-95e059d581b8")},
	"suits":           {img("1507003211169-0a1dd7228f2d"), img("1521572163474-6864f9cf17ab"), img("1594938298603-c8148c4dae35")},
	"evening":         {img("1566174053879-31528523f8ae"), img("1539008835657-9e8e9680c956"), img("1572804013309-59a88b7e92f1")},
	"traditional-men": {img("1603189343302-e603f7add05a"), img("1617137968427-85924c800a22"), img("1598808503746-f34c53b9323e")},
	"netela":          {img("1610030469983-98e550d6193c"), img("1534126511673-b6899657816a"), img("1583391733956-6c78276477e2")},
	"graduation":      {img("1523050854058-8df90110c9f1"), img("1627556704302-624286467c65"), img("1564013799919-ab600027ffc6")},
	"accessories":     {img("1584917865442-de89df76afd3"), img("1611923134239-b9be5816e23c"), img("1548036328-c9fa89d128fa")},
}

type seedItem struct {
	name, nameAm, slug      string // slug = category slug
	occasion, color, fabric string
	size, condition         string
	price, deposit          float64
	status                  string
	featured                bool
	chest, waist, length    float64
}

type seedShop struct {
	name, owner, phone, address string
	lat, lng                    float64
	verified                    bool
	items                       []seedItem
}

var seedShops = []seedShop{
	{
		name: "Addis Elegance Rentals", owner: "Marta Bekele", phone: "+251911000001",
		address: "Bole, near Edna Mall, Addis Ababa", lat: 8.9959, lng: 38.7898, verified: true,
		items: []seedItem{
			{"Royal Habesha Kemis", "ንጉሣዊ የሐበሻ ቀሚስ", "habesha-kemis", "Wedding", "White & Gold", "Shemma cotton", "M", "Excellent", 1200, 3000, "available", true, 92, 74, 140},
			{"Classic White Wedding Gown", "", "wedding", "Wedding", "Ivory", "Satin & Lace", "M", "Excellent", 3500, 8000, "available", true, 88, 70, 150},
			{"Emerald Evening Gown", "", "evening", "Gala", "Emerald", "Silk", "S", "Very good", 1800, 4000, "reserved", false, 84, 66, 148},
		},
	},
	{
		name: "Habesha Couture", owner: "Dawit Haile", phone: "+251911000002",
		address: "Piazza, Addis Ababa", lat: 9.0349, lng: 38.7515, verified: true,
		items: []seedItem{
			{"Gold-Trim Habesha Dress", "ወርቅ ያለው የሐበሻ ቀሚስ", "habesha-kemis", "Timket", "Cream & Gold", "Menen cotton", "L", "Excellent", 1500, 3500, "available", true, 96, 80, 142},
			{"Men's Traditional Jacket", "ባህላዊ ጃኬት", "traditional-men", "Holiday", "Beige", "Woven cotton", "L", "Good", 900, 2000, "available", false, 104, 0, 76},
			{"Netela with Tibeb", "ነጠላ ከጥበብ", "netela", "Church", "White & Red", "Cotton", "One size", "Excellent", 400, 800, "available", false, 0, 0, 0},
		},
	},
	{
		name: "Bole Bridal House", owner: "Hanna Tesfaye", phone: "+251911000003",
		address: "Megenagna, Addis Ababa", lat: 9.0206, lng: 38.8000, verified: false,
		items: []seedItem{
			{"Mermaid Wedding Dress", "", "wedding", "Wedding", "White", "Tulle", "S", "Excellent", 4200, 9000, "available", true, 82, 64, 152},
			{"Champagne Evening Dress", "", "evening", "Engagement", "Champagne", "Chiffon", "M", "Very good", 2000, 4500, "rented", false, 86, 68, 146},
			{"Bridesmaid Dress", "", "evening", "Wedding", "Dusty Rose", "Satin", "M", "Good", 1100, 2500, "available", false, 86, 70, 144},
		},
	},
	{
		name: "Gentleman's Wardrobe", owner: "Samuel Girma", phone: "+251911000004",
		address: "Kazanchis, Addis Ababa", lat: 9.0147, lng: 38.7700, verified: true,
		items: []seedItem{
			{"Navy Three-Piece Suit", "", "suits", "Formal", "Navy", "Wool blend", "L", "Excellent", 1600, 3500, "available", true, 106, 0, 78},
			{"Black Tuxedo", "", "suits", "Wedding", "Black", "Wool", "M", "Excellent", 2200, 5000, "available", true, 100, 0, 76},
			{"Graduation Gown & Cap", "", "graduation", "Graduation", "Black", "Polyester", "One size", "Good", 500, 1000, "cleaning", false, 0, 0, 120},
		},
	},
	{
		name: "Tradition & Grace", owner: "Selam Alemu", phone: "+251911000005",
		address: "Mexico Square, Addis Ababa", lat: 9.0107, lng: 38.7389, verified: false,
		items: []seedItem{
			{"Couple Matching Habesha Set", "ጥንድ የሐበሻ ልብስ", "habesha-kemis", "Wedding", "White & Green", "Shemma", "Couple", "Excellent", 2500, 6000, "available", true, 0, 0, 0},
			{"Gabi Handwoven Wrap", "ጋቢ", "netela", "Holiday", "Natural White", "Thick cotton", "One size", "Very good", 600, 1200, "available", false, 0, 0, 0},
			{"Men's Cultural Shirt", "የወንድ ባህላዊ ሸሚዝ", "traditional-men", "Event", "White", "Cotton", "M", "Good", 450, 900, "available", false, 98, 0, 74},
		},
	},
	{
		name: "Starlight Occasions", owner: "Bethlehem Kebede", phone: "+251911000006",
		address: "CMC, Addis Ababa", lat: 9.0270, lng: 38.8400, verified: true,
		items: []seedItem{
			{"Red Carpet Gown", "", "evening", "Gala", "Ruby Red", "Silk & Sequin", "S", "Excellent", 2800, 6000, "available", true, 82, 64, 150},
			{"Sparkle Graduation Dress", "", "graduation", "Graduation", "Silver", "Sequin", "M", "Very good", 1300, 3000, "available", false, 86, 68, 120},
			{"Designer Clutch & Jewelry Set", "", "accessories", "Any", "Gold", "Metal & Beads", "One size", "Excellent", 350, 700, "available", false, 0, 0, 0},
		},
	},
}

// SeedSampleData creates sample categories, shops and items for testing. It is
// idempotent: if any seeded shop already exists it does nothing.
func (s *Store) SeedSampleData(ctx context.Context, password string) ([]SeededShop, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM shops WHERE login_email LIKE '%@seed.local')`).Scan(&exists); err != nil {
		return nil, err
	}
	if exists {
		return nil, nil
	}

	// Categories (by slug).
	catID := map[string]string{}
	for i, c := range seedCategories {
		var id string
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO categories (name, name_am, slug, icon, sort)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name
			RETURNING id`, c.name, nz(c.nameAm), c.slug, c.icon, i).Scan(&id); err != nil {
			return nil, fmt.Errorf("seed category %s: %w", c.slug, err)
		}
		catID[c.slug] = id
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	out := []SeededShop{}
	for i, sh := range seedShops {
		email := fmt.Sprintf("shop%d@seed.local", i+1)
		var shopID string
		if err := s.pool.QueryRow(ctx, `
			INSERT INTO shops (owner_telegram_id, name, owner_name, phone, location, address,
			                   status, verified, login_email, login_password_hash)
			VALUES ($1,$2,$3,$4, ST_SetSRID(ST_MakePoint($6,$5),4326)::geography, $7,
			        'approved', $8, $9, $10)
			RETURNING id`,
			int64(900001+i), sh.name, sh.owner, sh.phone, sh.lat, sh.lng, sh.address,
			sh.verified, email, string(hash)).Scan(&shopID); err != nil {
			return nil, fmt.Errorf("seed shop %s: %w", sh.name, err)
		}

		for j, it := range sh.items {
			meas := measurementsJSON(it.chest, it.waist, it.length)
			var itemID string
			if err := s.pool.QueryRow(ctx, `
				INSERT INTO items (shop_id, category_id, name, name_am, description, occasion, color,
				                   fabric, condition, size, measurements, price_per_day, deposit,
				                   status, featured, rent_count, rating, rating_count)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
				RETURNING id`,
				shopID, catID[it.slug], it.name, nz(it.nameAm),
				itemDescription(it), it.occasion, it.color, it.fabric, it.condition, it.size,
				meas, it.price, it.deposit, it.status, it.featured,
				(i*3+j)%9, 4.0+float64((i+j)%10)/10.0, 3+(i+j)%12).Scan(&itemID); err != nil {
				return nil, fmt.Errorf("seed item %s: %w", it.name, err)
			}

			photos := photoSets[it.slug]
			for k, url := range photos {
				if _, err := s.pool.Exec(ctx,
					`INSERT INTO item_photos (item_id, url, sort) VALUES ($1,$2,$3)`,
					itemID, url, k); err != nil {
					return nil, err
				}
			}

			if j == 0 {
				for _, rv := range sampleReviews {
					if _, err := s.pool.Exec(ctx, `
						INSERT INTO reviews (item_id, shop_id, author_name, rating, comment)
						VALUES ($1,$2,$3,$4,$5)`,
						itemID, shopID, rv.name, rv.rating, rv.comment); err != nil {
						return nil, err
					}
				}
			}
		}
		out = append(out, SeededShop{Name: sh.name, Email: email})
	}
	return out, nil
}

func measurementsJSON(chest, waist, length float64) any {
	m := map[string]float64{}
	if chest > 0 {
		m["chest"] = chest
	}
	if waist > 0 {
		m["waist"] = waist
	}
	if length > 0 {
		m["length"] = length
	}
	if len(m) == 0 {
		return nil
	}
	b, _ := json.Marshal(m)
	return b
}

func itemDescription(it seedItem) string {
	return fmt.Sprintf("%s in %s, made of %s. Perfect for %s occasions. Condition: %s. Rental includes professional cleaning after return.",
		it.name, it.color, it.fabric, it.occasion, it.condition)
}

var sampleReviews = []struct {
	name    string
	rating  int
	comment string
}{
	{"Liya M.", 5, "Beautiful piece, fit perfectly and the shop was very kind. Highly recommend!"},
	{"Yonas T.", 4, "Great quality for the price. Pickup was quick and easy."},
	{"Sara A.", 5, "Looked stunning at my sister's wedding. Will rent again!"},
}
