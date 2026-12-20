package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/domain"
	"github.com/medicine-finder/backend/internal/store"
)

// renterShop returns the shop owned by the authenticated renter, or ErrNotFound.
func (s *Server) renterShop(r *http.Request) (*domain.Shop, error) {
	tid := claimsFrom(r.Context()).TelegramID
	return s.store.GetShopByOwner(r.Context(), tid)
}

// GET /api/renter/me — the renter's shop (null if not registered yet).
func (s *Server) handleRenterMe(w http.ResponseWriter, r *http.Request) {
	super := s.isSuperOwner(claimsFrom(r.Context()).Username)
	sh, err := s.renterShop(r)
	if err == store.ErrNotFound {
		writeJSON(w, http.StatusOK, map[string]any{"shop": nil, "super_owner": super})
		return
	} else if err != nil {
		serverError(w, "could not load shop", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shop": sh, "super_owner": super})
}

type registerShopReq struct {
	Name      string   `json:"name"`
	OwnerName string   `json:"owner_name"`
	Phone     string   `json:"phone"`
	Lat       *float64 `json:"lat"`
	Lng       *float64 `json:"lng"`
	Address   string   `json:"address"`
	LogoURL   string   `json:"logo_url"`
	BannerURL string   `json:"banner_url"`
	Photos    []string `json:"photos"`
}

// POST /api/renter — register a shop (stays pending until admin approval).
func (s *Server) handleRenterRegister(w http.ResponseWriter, r *http.Request) {
	var req registerShopReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	if _, err := s.renterShop(r); err == nil {
		writeErr(w, http.StatusConflict, "shop already registered")
		return
	}
	claims := claimsFrom(r.Context())
	sh, err := s.store.CreateShop(r.Context(), claims.TelegramID, store.ShopInput{
		Name: req.Name, OwnerName: req.OwnerName, Phone: req.Phone,
		Lat: req.Lat, Lng: req.Lng, Address: req.Address,
		LogoURL: req.LogoURL, BannerURL: req.BannerURL, Photos: req.Photos,
		Approved: s.isSuperOwner(claims.Username),
	})
	if err != nil {
		serverError(w, "could not register shop", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shop": sh})
}

// GET /api/renter/items — all the shop's items (any status).
func (s *Server) handleRenterItems(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	} else if err != nil {
		serverError(w, "could not load shop", err)
		return
	}
	items, err := s.store.ListShopItemsAll(r.Context(), sh.ID)
	if err != nil {
		serverError(w, "could not load items", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

type createItemReq struct {
	CategoryID  string   `json:"category_id"`
	Name        string   `json:"name"`
	NameAm      string   `json:"name_am"`
	Description string   `json:"description"`
	Occasion    string   `json:"occasion"`
	Color       string   `json:"color"`
	Fabric      string   `json:"fabric"`
	Condition   string   `json:"condition"`
	Size        string   `json:"size"`
	Chest       float64  `json:"chest"`
	Waist       float64  `json:"waist"`
	Length      float64  `json:"length"`
	PricePerDay float64  `json:"price_per_day"`
	Deposit     float64  `json:"deposit"`
	Photos      []string `json:"photos"`
}

// POST /api/renter/items
func (s *Server) handleRenterCreateItem(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	}
	var req createItemReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	item, err := s.store.CreateItem(r.Context(), sh.ID, store.ItemInput{
		CategoryID: req.CategoryID, Name: req.Name, NameAm: req.NameAm, Description: req.Description,
		Occasion: req.Occasion, Color: req.Color, Fabric: req.Fabric, Condition: req.Condition,
		Size: req.Size, Chest: req.Chest, Waist: req.Waist, Length: req.Length,
		PricePerDay: req.PricePerDay, Deposit: req.Deposit, Photos: req.Photos,
	})
	if err != nil {
		serverError(w, "could not create item", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}

// PUT /api/renter/items/{id} — edit an item's details (not its photos). Allowed
// at most store.MaxItemEdits times; after that the owner must delete and repost.
func (s *Server) handleRenterUpdateItem(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	}
	var req createItemReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	item, err := s.store.UpdateItem(r.Context(), sh.ID, chi.URLParam(r, "id"), store.ItemInput{
		CategoryID: req.CategoryID, Name: req.Name, NameAm: req.NameAm, Description: req.Description,
		Occasion: req.Occasion, Color: req.Color, Fabric: req.Fabric, Condition: req.Condition,
		Size: req.Size, Chest: req.Chest, Waist: req.Waist, Length: req.Length,
		PricePerDay: req.PricePerDay, Deposit: req.Deposit, // Photos intentionally omitted — not editable
	})
	switch err {
	case nil:
		writeJSON(w, http.StatusOK, map[string]any{"item": item})
	case store.ErrEditLimit:
		writeErr(w, http.StatusConflict, "You've edited this item 3 times. Please delete it and post it again to make more changes.")
	case store.ErrNotFound:
		writeErr(w, http.StatusNotFound, "item not found")
	default:
		serverError(w, "could not update item", err)
	}
}

type statusReq struct {
	Status string `json:"status"`
}

// PATCH /api/renter/items/{id}/status
func (s *Server) handleRenterItemStatus(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	}
	var req statusReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	err = s.store.UpdateItemStatus(r.Context(), sh.ID, chi.URLParam(r, "id"), req.Status)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusBadRequest, "unknown item or status")
		return
	} else if err != nil {
		serverError(w, "could not update status", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// DELETE /api/renter/items/{id}
func (s *Server) handleRenterDeleteItem(w http.ResponseWriter, r *http.Request) {
	sh, err := s.renterShop(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "register your shop first")
		return
	}
	err = s.store.DeleteItem(r.Context(), sh.ID, chi.URLParam(r, "id"))
	switch err {
	case nil:
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case store.ErrHasBookings:
		writeErr(w, http.StatusConflict, err.Error())
	case store.ErrNotFound:
		writeErr(w, http.StatusNotFound, "item not found")
	default:
		serverError(w, "could not delete item", err)
	}
}
