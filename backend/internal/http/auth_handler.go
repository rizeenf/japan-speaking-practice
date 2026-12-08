package http

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rizeenf/japan-speaking-practice/backend/internal/auth"
	"github.com/rizeenf/japan-speaking-practice/backend/internal/db"
)

const (
	refreshCookie = "refresh_token"
	refreshPath   = "/api/auth" // cookie hanya dikirim ke endpoint auth
	ctxUserID     = "userID"    // key di gin.Context
	minPassword   = 8
)

type authHandler struct {
	pool         *pgxpool.Pool
	q            *db.Queries
	tokens       *auth.Tokens
	cookieSecure bool // true di production (HTTPS)
}

type userDTO struct {
	ID          int64  `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Timezone    string `json:"timezone"`
}

func toUserDTO(u db.User) userDTO {
	return userDTO{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Timezone: u.Timezone}
}

type authResponse struct {
	AccessToken string  `json:"access_token"`
	User        userDTO `json:"user"`
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// register: POST /api/auth/register
func (h *authHandler) register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "body JSON tidak valid")
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if _, err := mail.ParseAddress(req.Email); err != nil {
		badRequest(c, "email tidak valid")
		return
	}
	if utf8.RuneCountInString(req.Password) < minPassword {
		badRequest(c, "password minimal 8 karakter")
		return
	}
	if len(req.Password) > 72 { // batas input bcrypt
		badRequest(c, "password terlalu panjang")
		return
	}
	if req.DisplayName == "" || utf8.RuneCountInString(req.DisplayName) > 50 {
		badRequest(c, "nama tampilan wajib diisi (maks 50 karakter)")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		internalError(c, err)
		return
	}

	// users + user_stats dibuat dalam satu transaksi: semua atau tidak sama sekali.
	ctx := c.Request.Context()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	defer tx.Rollback(ctx) // tidak berefek kalau Commit sudah sukses

	qtx := h.q.WithTx(tx)
	user, err := qtx.CreateUser(ctx, db.CreateUserParams{
		Email: req.Email, PasswordHash: hash, DisplayName: req.DisplayName,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		// errors.As: cek apakah error (atau error yang dibungkusnya) bertipe PgError.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			c.JSON(http.StatusConflict, gin.H{"error": "email sudah terdaftar"})
			return
		}
		internalError(c, err)
		return
	}
	if err := qtx.CreateUserStats(ctx, user.ID); err != nil {
		internalError(c, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		internalError(c, err)
		return
	}

	h.issue(c, http.StatusCreated, user)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// login: POST /api/auth/login
func (h *authHandler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "body JSON tidak valid")
		return
	}
	user, err := h.q.GetUserByEmail(c.Request.Context(), strings.TrimSpace(req.Email))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		internalError(c, err)
		return
	}
	// Pesan sama untuk "email tidak ada" dan "password salah",
	// supaya tidak bisa dipakai menebak email yang terdaftar.
	if err != nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "email atau password salah"})
		return
	}
	h.issue(c, http.StatusOK, user)
}

// refresh: POST /api/auth/refresh
// Menukar refresh token (cookie) dengan access token baru. Refresh token
// lama langsung dicabut dan diganti yang baru (rotasi).
func (h *authHandler) refresh(c *gin.Context) {
	token, err := c.Cookie(refreshCookie)
	if err != nil || token == "" {
		unauthorized(c)
		return
	}
	ctx := c.Request.Context()
	userID, err := h.q.ConsumeRefreshToken(ctx, auth.HashRefresh(token))
	if errors.Is(err, pgx.ErrNoRows) {
		h.clearCookie(c)
		unauthorized(c)
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	user, err := h.q.GetUserByID(ctx, userID)
	if err != nil {
		internalError(c, err)
		return
	}
	h.issue(c, http.StatusOK, user)
}

// logout: POST /api/auth/logout
func (h *authHandler) logout(c *gin.Context) {
	if token, err := c.Cookie(refreshCookie); err == nil && token != "" {
		if err := h.q.RevokeRefreshToken(c.Request.Context(), auth.HashRefresh(token)); err != nil {
			internalError(c, err)
			return
		}
	}
	h.clearCookie(c)
	c.Status(http.StatusNoContent)
}

type meResponse struct {
	User  userDTO     `json:"user"`
	Stats db.UserStat `json:"stats"`
}

// me: GET /api/me (wajib login)
func (h *authHandler) me(c *gin.Context) {
	id := c.GetInt64(ctxUserID)
	ctx := c.Request.Context()
	user, err := h.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) { // user dihapus tapi token masih berlaku
		unauthorized(c)
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	stats, err := h.q.GetUserStats(ctx, id)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, meResponse{User: toUserDTO(user), Stats: stats})
}

// issue membuat access token + refresh token baru, menyimpan hash
// refresh token, menaruhnya di cookie httpOnly, lalu menulis response.
func (h *authHandler) issue(c *gin.Context, status int, user db.User) {
	access, err := h.tokens.NewAccess(user.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	refresh, err := auth.NewRefresh()
	if err != nil {
		internalError(c, err)
		return
	}
	expires := time.Now().Add(auth.RefreshTTL)
	err = h.q.CreateRefreshToken(c.Request.Context(), db.CreateRefreshTokenParams{
		UserID:    user.ID,
		TokenHash: auth.HashRefresh(refresh),
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	if err != nil {
		internalError(c, err)
		return
	}
	h.setCookie(c, refresh, int(auth.RefreshTTL.Seconds()))
	c.JSON(status, authResponse{AccessToken: access, User: toUserDTO(user)})
}

func (h *authHandler) setCookie(c *gin.Context, value string, maxAge int) {
	// SameSite=Lax: localhost:5173 dan localhost:8080 dianggap "same-site"
	// (port tidak dihitung), jadi cookie tetap terkirim dari frontend.
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookie, value, maxAge, refreshPath, "", h.cookieSecure, true)
}

func (h *authHandler) clearCookie(c *gin.Context) {
	h.setCookie(c, "", -1)
}

// requireAuth menolak request tanpa access token valid di header
// "Authorization: Bearer <token>".
func requireAuth(tokens *auth.Tokens) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := bearerUser(c, tokens)
		if !ok {
			unauthorized(c)
			return
		}
		c.Set(ctxUserID, id)
		c.Next()
	}
}

// optionalAuth mengisi userID kalau token valid, tapi tetap meneruskan
// request tamu (tanpa header). Token yang ada tapi tidak valid ditolak
// 401, supaya frontend tahu harus refresh.
func optionalAuth(tokens *auth.Tokens) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.Next()
			return
		}
		id, ok := bearerUser(c, tokens)
		if !ok {
			unauthorized(c)
			return
		}
		c.Set(ctxUserID, id)
		c.Next()
	}
}

func bearerUser(c *gin.Context, tokens *auth.Tokens) (int64, bool) {
	raw, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	if !found {
		return 0, false
	}
	id, err := tokens.ParseAccess(raw)
	return id, err == nil
}

func unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "belum login atau sesi berakhir"})
}

func badRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, gin.H{"error": msg})
}
