package handlers

import (
	"encoding/json"
	"errors"
	//"go/token"
	//"maps"

	//"os/user"

	//"go/token"
	"log"
	"net/http"
	"strings"
	"time"

	//"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/migz-0day/tasktrail/backend/internal/auth"
	"github.com/migz-0day/tasktrail/backend/internal/database"
	"github.com/migz-0day/tasktrail/backend/internal/middleware"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	DB *pgxpool.Pool
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := database.GetUsers(r.Context(), h.DB)
	if err != nil {
		log.Printf("getusers database error %v", err)
		http.Error(w, "failed to retrieve users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		return
	}
}

type RegisterUserReq struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input RegisterUserReq

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	input.FullName = strings.TrimSpace(input.FullName)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	if input.FullName == "" || input.Email == "" || input.Password == "" {
		http.Error(w, "all fields are required", http.StatusBadRequest)
		return
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		http.Error(w, "password must be between 8 and 72", http.StatusBadRequest)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("password hashing error %v", err)
		http.Error(w, "could not process registration", http.StatusInternalServerError)
		return
	}
	user, err := database.CreateUser(
		r.Context(),
		h.DB,
		database.CreateUserInput{
			FullName:     input.FullName,
			Email:        input.Email,
			PasswordHash: string(passwordHash),
		},
		//input.FullName,
		//input.Email,
		//string(passwordHash),
	)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "An account with this email already exists", http.StatusConflict)
			return
		}

		log.Printf("createUser database error %v", err)
		http.Error(w, "could not create account", http.StatusInternalServerError)
		return

	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("user response encoding error %v", err)
	}
}

type LoginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input LoginReq
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if input.Email == "" || input.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	credentials, err := database.GetUserByemail(
		r.Context(),
		h.DB,
		input.Email,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "invalid email or password", http.StatusInternalServerError)
			return
		}
	}

	if credentials.User.Status != "active" {
		http.Error(w, "this account is disabled", http.StatusForbidden)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(input.Password)); err != nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateToken()
	if err != nil {
		log.Printf("session token generation errror %v", err)
		http.Error(w, "login failed", http.StatusInternalServerError)
		return
	}

	tokenHash := auth.HashToken(token)
	expiresAt := time.Now().Add(24 * time.Hour)

	err = database.CreateSession(
		r.Context(),
		h.DB,
		database.SeshData{
			UserId:    credentials.User.ID,
			TokenHash: tokenHash,
			ExpiresAt: expiresAt,
		},
		//credentials.User.ID,
		//tokenHash,
		//expiresAt,
	)
	if err != nil {
		log.Printf("session creation error %v", err)
		http.Error(w, "login failed", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "tasktrail_sesh",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
	})

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(credentials.User); err != nil {
		log.Printf("login response encoding error %v", err)
	}
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "user ID not found", http.StatusUnauthorized)
		return
	}
	user, err := database.GetUserByID(r.Context(), h.DB, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "user not found", http.StatusUnauthorized)
		return
	}

	if err != nil {
		log.Printf("got current user %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("tasktrail_sesh")
	if err == nil {
		tokenHash := auth.HashToken(cookie.Value)
		err = database.RevokeSession(
			r.Context(),
			h.DB,
			tokenHash,
		)
		if err != nil {
			log.Printf("revoke session %v", err)
			http.Error(w, "interanal server error", http.StatusInternalServerError)
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "tasktrail_sesh",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "logged out successfully"})
}
