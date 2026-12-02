package handlers

import (
	"net/http"
	"strings"

	"github.com/TanishKulkarni/food-roulette/backend/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthHandler struct {
	DB     *pgxpool.Pool
	Secret string
}

type registerReq struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var r registerReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, _ := auth.HashPassword(r.Password)
	var id string
	err := h.DB.QueryRow(c, `INSERT INTO users(name,email,password_hash) VALUES($1,$2,$3) RETURNING id`,
		r.Name, strings.ToLower(r.Email), hash).Scan(&id)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}
	tok, _ := auth.IssueToken(id, h.Secret)
	c.JSON(http.StatusCreated, gin.H{"token": tok, "user_id": id})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var r loginReq
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var id, hash string
	err := h.DB.QueryRow(c, `SELECT id, password_hash FROM users WHERE email=$1`,
		strings.ToLower(r.Email)).Scan(&id, &hash)
	if err != nil || !auth.CheckPassword(hash, r.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	tok, _ := auth.IssueToken(id, h.Secret)
	c.JSON(http.StatusOK, gin.H{"token": tok, "user_id": id})
}

func Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user_id": c.GetString("userID")})
}
