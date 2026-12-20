package httpapi

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/auth"
	"github.com/medicine-finder/backend/internal/domain"
	"github.com/medicine-finder/backend/internal/store"
)

// optionalUserID returns the customer's app_users.id if a valid customer token
// is present, else "". Used to annotate listings with the wishlist flag.
func (s *Server) optionalUserID(r *http.Request) string {
	tok := bearer(r)
	if tok == "" {
		return ""
	}
	claims, err := s.jwt.Parse(tok)
	if err != nil || claims.Role != auth.RoleCustomer {
		return ""
	}
	return claims.Subject
}

func qfloat(r *http.Request, key string) *float64 {
	if v := r.URL.Query().Get(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return &f
		}
	}
	return nil
}

func qint(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// GET /api/categories
func (s *Server) handleListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.store.ListCategories(r.Context())
	if err != nil {
		serverError(w, "could not load categories", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

// GET /api/items — catalog with filters and sort.
func (s *Server) handleListItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := store.ItemListParams{
		Query:      q.Get("q"),
		CategoryID: q.Get("category"),
		Occasion:   q.Get("occasion"),
		Size:       q.Get("size"),
		Color:      q.Get("color"),
		ShopID:     q.Get("shop"),
		MinPrice:   qfloat(r, "min_price"),
		MaxPrice:   qfloat(r, "max_price"),
		Featured:   q.Get("featured") == "true",
		Sort:       q.Get("sort"),
		Lat:        qfloat(r, "lat"),
		Lng:        qfloat(r, "lng"),
		Limit:      qint(r, "limit", 40),
		Offset:     qint(r, "offset", 0),
		UserID:     s.optionalUserID(r),
	}
	items, err := s.store.ListItems(r.Context(), p)
	if err != nil {
		serverError(w, "could not load items", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

// GET /api/items/{id}
func (s *Server) handleGetItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := s.optionalUserID(r)
	item, err := s.store.GetItem(r.Context(), id, userID)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusNotFound, "item not found")
		return
	} else if err != nil {
		serverError(w, "could not load item", err)
		return
	}
	reviews, _ := s.store.ListItemReviews(r.Context(), id, 20)
	catID := ""
	if item.CategoryID != nil {
		catID = *item.CategoryID
	}
	similar, _ := s.store.SimilarItems(r.Context(), id, catID, 8)
	writeJSON(w, http.StatusOK, map[string]any{
		"item":    item,
		"reviews": reviews,
		"similar": similar,
	})
}

// GET /api/shops/{id}
func (s *Server) handleGetShop(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	shop, err := s.store.GetShop(r.Context(), id)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusNotFound, "shop not found")
		return
	} else if err != nil {
		serverError(w, "could not load shop", err)
		return
	}
	items, err := s.store.ListItems(r.Context(), store.ItemListParams{
		ShopID: id, Limit: 60, UserID: s.optionalUserID(r),
	})
	if err != nil {
		serverError(w, "could not load shop items", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shop": shop, "items": items})
}

// GET /api/shops/nearby?lat=&lng=&radius=&limit=
func (s *Server) handleShopsNearby(w http.ResponseWriter, r *http.Request) {
	lat, lng := qfloat(r, "lat"), qfloat(r, "lng")
	if lat == nil || lng == nil {
		writeErr(w, http.StatusBadRequest, "lat and lng are required")
		return
	}
	radius := float64(qint(r, "radius", 8000))
	shops, err := s.store.ListShopsNearby(r.Context(), *lat, *lng, radius, qint(r, "limit", 60))
	if err != nil {
		serverError(w, "could not load nearby shops", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shops": shops, "count": len(shops)})
}

// GET /api/home — banners + curated sections.
func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	userID := s.optionalUserID(r)
	lat, lng := qfloat(r, "lat"), qfloat(r, "lng")
	trending, _ := s.store.ListItems(r.Context(), store.ItemListParams{Sort: "popular", Limit: 10, UserID: userID})
	newest, _ := s.store.ListItems(r.Context(), store.ItemListParams{Sort: "newest", Limit: 10, UserID: userID})
	featured, _ := s.store.ListItems(r.Context(), store.ItemListParams{Featured: true, Limit: 10, UserID: userID})
	cats, _ := s.store.ListCategories(r.Context())
	nearby := []domain.NearbyShop{}
	if lat != nil && lng != nil {
		nearby, _ = s.store.ListShopsNearby(r.Context(), *lat, *lng, 15000, 12)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"categories":   cats,
		"trending":     trending,
		"new_arrivals": newest,
		"featured":     featured,
		"nearby_shops": nearby,
	})
}

// ---- wishlist (customer) ----

func (s *Server) handleGetWishlist(w http.ResponseWriter, r *http.Request) {
	userID := claimsFrom(r.Context()).Subject
	items, err := s.store.ListWishlist(r.Context(), userID)
	if err != nil {
		serverError(w, "could not load wishlist", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) handleAddWishlist(w http.ResponseWriter, r *http.Request) {
	userID := claimsFrom(r.Context()).Subject
	if err := s.store.AddWishlist(r.Context(), userID, chi.URLParam(r, "id")); err != nil {
		serverError(w, "could not add to wishlist", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleRemoveWishlist(w http.ResponseWriter, r *http.Request) {
	userID := claimsFrom(r.Context()).Subject
	if err := s.store.RemoveWishlist(r.Context(), userID, chi.URLParam(r, "id")); err != nil {
		serverError(w, "could not remove from wishlist", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
