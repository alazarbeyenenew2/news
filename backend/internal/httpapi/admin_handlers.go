package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/medicine-finder/backend/internal/store"
)

// GET /api/admin/overview
func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	counts, err := s.store.Overview(r.Context())
	if err != nil {
		serverError(w, "could not load overview", err)
		return
	}
	writeJSON(w, http.StatusOK, counts)
}

// GET /api/admin/shops?status=&limit=&offset=
func (s *Server) handleAdminListShops(w http.ResponseWriter, r *http.Request) {
	shops, err := s.store.ListShops(r.Context(), r.URL.Query().Get("status"),
		qint(r, "limit", 50), qint(r, "offset", 0))
	if err != nil {
		serverError(w, "could not load shops", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shops": shops, "count": len(shops)})
}

// GET /api/admin/shops/{id}
func (s *Server) handleAdminGetShop(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	shop, err := s.store.GetShop(r.Context(), id)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusNotFound, "shop not found")
		return
	} else if err != nil {
		serverError(w, "could not load shop", err)
		return
	}
	items, _ := s.store.ListShopItemsAll(r.Context(), id)
	writeJSON(w, http.StatusOK, map[string]any{"shop": shop, "items": items})
}

// POST /api/admin/shops/{id}/approve
func (s *Server) handleApproveShop(w http.ResponseWriter, r *http.Request) {
	if err := s.store.SetShopApproval(r.Context(), chi.URLParam(r, "id"), true); err != nil {
		serverError(w, "could not approve shop", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// POST /api/admin/shops/{id}/reject
func (s *Server) handleRejectShop(w http.ResponseWriter, r *http.Request) {
	if err := s.store.SetShopApproval(r.Context(), chi.URLParam(r, "id"), false); err != nil {
		serverError(w, "could not reject shop", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// GET /api/admin/categories
func (s *Server) handleAdminListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.store.ListCategories(r.Context())
	if err != nil {
		serverError(w, "could not load categories", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

type createCategoryReq struct {
	Name   string `json:"name"`
	NameAm string `json:"name_am"`
	Slug   string `json:"slug"`
	Icon   string `json:"icon"`
	Sort   int    `json:"sort"`
}

// POST /api/admin/categories
func (s *Server) handleAdminCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req createCategoryReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name == "" || req.Slug == "" {
		writeErr(w, http.StatusBadRequest, "name and slug are required")
		return
	}
	cat, err := s.store.CreateCategory(r.Context(), req.Name, req.NameAm, req.Slug, req.Icon, req.Sort)
	if err != nil {
		serverError(w, "could not create category", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"category": cat})
}
