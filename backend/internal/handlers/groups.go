package handlers

import (
	"crypto/rand"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GroupHandler struct{ DB *pgxpool.Pool }

const codeChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func newInviteCode() string {
	b := make([]byte, 6)
	rand.Read(b)
	for i := range b {
		b[i] = codeChars[int(b[i])%len(codeChars)]
	}
	return string(b)
}

func (h *GroupHandler) Create(c *gin.Context) {
	var r struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uid := c.GetString("userID")
	tx, err := h.DB.Begin(c)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	defer tx.Rollback(c)

	var id, code string
	code = newInviteCode()
	err = tx.QueryRow(c, `INSERT INTO groups(name,invite_code,owner_id) VALUES($1,$2,$3) RETURNING id`,
		r.Name, code, uid).Scan(&id)
	if err != nil {
		c.JSON(500, gin.H{"error": "could not create group"})
		return
	}
	if _, err = tx.Exec(c, `INSERT INTO group_members(group_id,user_id,role) VALUES($1,$2,'admin')`, id, uid); err != nil {
		c.JSON(500, gin.H{"error": "could not add owner"})
		return
	}
	tx.Commit(c)
	c.JSON(http.StatusCreated, gin.H{"id": id, "name": r.Name, "invite_code": code})
}

func (h *GroupHandler) Join(c *gin.Context) {
	var r struct {
		Code string `json:"invite_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var gid, name string
	err := h.DB.QueryRow(c, `SELECT id,name FROM groups WHERE invite_code=$1`,
		strings.ToUpper(strings.TrimSpace(r.Code))).Scan(&gid, &name)
	if err == pgx.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "invalid invite code"})
		return
	}
	_, err = h.DB.Exec(c, `INSERT INTO group_members(group_id,user_id) VALUES($1,$2) ON CONFLICT DO NOTHING`,
		gid, c.GetString("userID"))
	if err != nil {
		c.JSON(500, gin.H{"error": "could not join"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": gid, "name": name})
}

func (h *GroupHandler) Mine(c *gin.Context) {
	rows, err := h.DB.Query(c, `SELECT g.id,g.name,g.invite_code,m.role FROM groups g
		JOIN group_members m ON m.group_id=g.id WHERE m.user_id=$1 ORDER BY g.created_at DESC`,
		c.GetString("userID"))
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, name, code, role string
		rows.Scan(&id, &name, &code, &role)
		out = append(out, gin.H{"id": id, "name": name, "invite_code": code, "role": role})
	}
	c.JSON(http.StatusOK, out)
}

func (h *GroupHandler) Members(c *gin.Context) {
	gid, uid := c.Param("id"), c.GetString("userID")
	var ok bool
	h.DB.QueryRow(c, `SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id=$1 AND user_id=$2)`, gid, uid).Scan(&ok)
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "not a member"})
		return
	}
	rows, err := h.DB.Query(c, `SELECT u.id,u.name,m.role FROM group_members m
		JOIN users u ON u.id=m.user_id WHERE m.group_id=$1`, gid)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, name, role string
		rows.Scan(&id, &name, &role)
		out = append(out, gin.H{"id": id, "name": name, "role": role})
	}
	c.JSON(http.StatusOK, out)
}
