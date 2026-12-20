package httpapi

import (
	"log"
	"net/http"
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
	Token string `json:"token"`
	User  any    `json:"user,omitempty"`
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

// POST /api/auth/telegram — authenticate an end user from the user Mini App.
func (s *Server) handleUserAuth(w http.ResponseWriter, r *http.Request) {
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
	token, err := s.jwt.Issue(u.ID, auth.RoleUser, u.TelegramID, sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: u})
}

// POST /api/pharmacy/auth/telegram — authenticate a pharmacy owner from the
// pharmacy Mini App. The pharmacy record itself is created at registration.
func (s *Server) handlePharmacyAuth(w http.ResponseWriter, r *http.Request) {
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
	token, err := s.jwt.Issue("", auth.RolePharmacy, tu.ID, sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	// Include the existing pharmacy (if any) so the app can route.
	ph, _ := s.store.GetPharmacyByOwner(r.Context(), tu.ID)
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: ph})
}

type pharmacyLoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /api/pharmacy/login — email/password sign-in for pharmacies that have a
// login set (seeded/test accounts). Issues the same pharmacy-role token as the
// Telegram flow, keyed to the pharmacy's owner Telegram id.
func (s *Server) handlePharmacyLogin(w http.ResponseWriter, r *http.Request) {
	var req pharmacyLoginReq
	if err := decode(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	ownerTG, hash, err := s.store.PharmacyLoginByEmail(r.Context(), req.Email)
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
	token, err := s.jwt.Issue("", auth.RolePharmacy, ownerTG, sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	ph, _ := s.store.GetPharmacyByOwner(r.Context(), ownerTG)
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: ph})
}

type adminLoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /api/admin/login
func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	var req adminLoginReq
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
	token, err := s.jwt.Issue(admin.ID, auth.RoleAdmin, 0, sessionTTL)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, sessionResp{Token: token, User: admin})
}
