package httpapi

import (
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/medicine-finder/backend/internal/auth"
	"github.com/medicine-finder/backend/internal/store"
	"github.com/medicine-finder/backend/internal/telegram"
)

const sessionTTL = 7 * 24 * time.Hour

type telegramAuthReq struct {
	InitData string `json:"init_data"`
}

type sessionResp struct {
	Token      string `json:"token"`
	User       any    `json:"user,omitempty"`
	SuperOwner bool   `json:"super_owner,omitempty"`
}

// verifyInitData validates signed Mini App initData, falling back to an
// unsigned parse only when the bot token is unset (local dev).
func verifyInitData(initData, botToken string) (*telegram.User, error) {
	if botToken == "" {
		log.Println("WARNING: bot token unset — accepting unsigned initData (dev only)")
		return telegram.ParseUserUnsafe(initData)
	}
	return telegram.CheckInitData(initData, botToken, 24*time.Hour)
}

// POST /api/auth/telegram — authenticate a customer from the Mini App.
func (s *Server) handleCustomerAuth(w http.ResponseWriter, r *http.Request) {
	var req telegramAuthReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	tu, err := verifyInitData(req.InitData, s.cfg.UserBotToken)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "invalid init data")
		return
	}
	u, err := s.store.UpsertAppUser(r.Context(), tu)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not save user")
		return
	}
	token, err := s.jwt.Issue(u.ID, auth.RoleCustomer, u.TelegramID, tu.Username, sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: u})
}

// isSuperOwner reports whether a Telegram username is configured as an
// auto-approved shop owner.
func (s *Server) isSuperOwner(username string) bool {
	u := strings.ToLower(strings.TrimPrefix(username, "@"))
	if u == "" {
		return false
	}
	for _, su := range s.cfg.SuperOwnerUsernames {
		if su == u {
			return true
		}
	}
	return false
}

// POST /api/renter/auth/telegram — authenticate a shop owner from the renter
// Mini App. The shop record itself is created at registration.
func (s *Server) handleRenterAuth(w http.ResponseWriter, r *http.Request) {
	var req telegramAuthReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	tu, err := verifyInitData(req.InitData, s.cfg.PharmacyBotToken)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, "invalid init data")
		return
	}
	token, err := s.jwt.Issue("", auth.RoleRenter, tu.ID, tu.Username, sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	// Super owners are auto-approved: if they already registered a shop that is
	// still pending, approve it now.
	if s.isSuperOwner(tu.Username) {
		if err := s.store.ApproveShopByOwner(r.Context(), tu.ID); err != nil {
			log.Printf("super-owner approve: %v", err)
		}
	}
	sh, _ := s.store.GetShopByOwner(r.Context(), tu.ID)
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: sh, SuperOwner: s.isSuperOwner(tu.Username)})
}

type passwordLoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /api/renter/login — email/password sign-in for shops that have a login
// set (seeded/test accounts). Issues the same renter-role token as Telegram.
func (s *Server) handleRenterLogin(w http.ResponseWriter, r *http.Request) {
	var req passwordLoginReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ownerTG, hash, err := s.store.ShopLoginByEmail(r.Context(), req.Email)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "login failed")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	token, err := s.jwt.Issue("", auth.RoleRenter, ownerTG, "", sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	sh, _ := s.store.GetShopByOwner(r.Context(), ownerTG)
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: sh})
}

// POST /api/admin/login
func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var req passwordLoginReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	admin, hash, err := s.store.GetAdminByEmail(r.Context(), req.Email)
	if err == store.ErrNotFound {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "login failed")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		writeErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	token, err := s.jwt.Issue(admin.ID, auth.RoleAdmin, 0, "", sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: admin})
}
