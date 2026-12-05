package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionHandler struct{ DB *pgxpool.Pool }

func (h *SessionHandler) isMember(c *gin.Context, groupID string) bool {
	var ok bool
	h.DB.QueryRow(c, `SELECT EXISTS(SELECT 1 FROM group_members WHERE group_id=$1 AND user_id=$2)`,
		groupID, c.GetString("userID")).Scan(&ok)
	return ok
}

func (h *SessionHandler) groupOf(c *gin.Context, sid string) (string, time.Time, bool) {
	var gid string
	var ends time.Time
	err := h.DB.QueryRow(c, `SELECT group_id, ends_at FROM sessions WHERE id=$1`, sid).Scan(&gid, &ends)
	if err != nil || !h.isMember(c, gid) {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return "", ends, false
	}
	return gid, ends, true
}

// POST /api/groups/:id/sessions  (admin only)
func (h *SessionHandler) Create(c *gin.Context) {
	gid := c.Param("id")
	var role string
	h.DB.QueryRow(c, `SELECT role FROM group_members WHERE group_id=$1 AND user_id=$2`,
		gid, c.GetString("userID")).Scan(&role)
	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only the group admin can start voting"})
		return
	}
	var r struct {
		Restaurant      string   `json:"restaurant" binding:"required"`
		DurationSeconds int      `json:"duration_seconds" binding:"required,min=30,max=3600"`
		Items           []string `json:"items" binding:"required,min=2,max=5"`
		Reasons         []string `json:"reasons"`
	}
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tx, err := h.DB.Begin(c)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	defer tx.Rollback(c)

	var sid string
	var ends time.Time
	err = tx.QueryRow(c, `INSERT INTO sessions(group_id,restaurant,ends_at)
		VALUES($1,$2, now() + make_interval(secs => $3)) RETURNING id, ends_at`,
		gid, r.Restaurant, r.DurationSeconds).Scan(&sid, &ends)
	if err != nil {
		c.JSON(500, gin.H{"error": "could not create session"})
		return
	}
	items := []gin.H{}
	for i, name := range r.Items {
		reason := ""
		if i < len(r.Reasons) {
			reason = r.Reasons[i]
		}
		var iid string
		if err := tx.QueryRow(c, `INSERT INTO items(session_id,name,reason) VALUES($1,$2,$3) RETURNING id`,
			sid, name, reason).Scan(&iid); err != nil {
			c.JSON(500, gin.H{"error": "could not add items"})
			return
		}
		items = append(items, gin.H{"id": iid, "name": name, "reason": reason})
	}
	if err := tx.Commit(c); err != nil {
		c.JSON(500, gin.H{"error": "could not save session"})
		return
	}
	go h.notifyGroup(gid, c.GetString("userID"),
		"🍕 Time to vote!",
		"Vote started for "+r.Restaurant+". Tap to pick your dish!",
		map[string]string{"session_id": sid})
	c.JSON(http.StatusCreated, gin.H{"id": sid, "restaurant": r.Restaurant, "ends_at": ends, "items": items})
}

// GET /api/sessions/:id
func (h *SessionHandler) Get(c *gin.Context) {
	sid := c.Param("id")
	gid, ends, ok := h.groupOf(c, sid)
	if !ok {
		return
	}
	rows, _ := h.DB.Query(c, `SELECT id,name,COALESCE(reason,'') FROM items WHERE session_id=$1`, sid)
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, name, reason string
		rows.Scan(&id, &name, &reason)
		items = append(items, gin.H{"id": id, "name": name, "reason": reason})
	}
	var myVote *string
	h.DB.QueryRow(c, `SELECT item_id FROM votes WHERE session_id=$1 AND user_id=$2`, sid, c.GetString("userID")).Scan(&myVote)

	// live counters: how many voted vs. group size (no per-dish counts, so results stay hidden)
	var votedCount, memberCount int
	h.DB.QueryRow(c, `SELECT COUNT(*) FROM votes WHERE session_id=$1`, sid).Scan(&votedCount)
	h.DB.QueryRow(c, `SELECT COUNT(*) FROM group_members WHERE group_id=$1`, gid).Scan(&memberCount)

	c.JSON(http.StatusOK, gin.H{
		"id": sid, "ends_at": ends, "closed": time.Now().After(ends),
		"seconds_left": max(0, int(time.Until(ends).Seconds())),
		"items":        items, "my_vote": myVote,
		"voted_count": votedCount, "member_count": memberCount,
	})
}

// POST /api/sessions/:id/vote
func (h *SessionHandler) Vote(c *gin.Context) {
	sid := c.Param("id")
	_, ends, ok := h.groupOf(c, sid)
	if !ok {
		return
	}
	if time.Now().After(ends) {
		c.JSON(http.StatusForbidden, gin.H{"error": "voting is closed"})
		return
	}
	var r struct {
		ItemID string `json:"item_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var valid bool
	h.DB.QueryRow(c, `SELECT EXISTS(SELECT 1 FROM items WHERE id=$1 AND session_id=$2)`, r.ItemID, sid).Scan(&valid)
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item not in this session"})
		return
	}
	// one vote per user; voting again changes the vote
	_, err := h.DB.Exec(c, `INSERT INTO votes(session_id,user_id,item_id) VALUES($1,$2,$3)
		ON CONFLICT (session_id,user_id) DO UPDATE SET item_id=EXCLUDED.item_id`,
		sid, c.GetString("userID"), r.ItemID)
	if err != nil {
		c.JSON(500, gin.H{"error": "could not vote"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GET /api/sessions/:id/results  (only after timer ends)
func (h *SessionHandler) Results(c *gin.Context) {
	sid := c.Param("id")
	_, ends, ok := h.groupOf(c, sid)
	if !ok {
		return
	}
	if time.Now().Before(ends) {
		c.JSON(http.StatusForbidden, gin.H{"error": "results hidden until voting ends",
			"seconds_left": int(time.Until(ends).Seconds())})
		return
	}
	rows, err := h.DB.Query(c, `SELECT i.id, i.name, COUNT(v.user_id) AS votes
		FROM items i LEFT JOIN votes v ON v.item_id=i.id
		WHERE i.session_id=$1 GROUP BY i.id,i.name ORDER BY votes DESC, i.name`, sid)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, name string
		var n int
		rows.Scan(&id, &name, &n)
		out = append(out, gin.H{"id": id, "name": name, "votes": n})
	}
	var winner any
	if len(out) > 0 && out[0]["votes"].(int) > 0 {
		winner = out[0]
	}
	c.JSON(http.StatusOK, gin.H{"winner": winner, "results": out})
}

// GET /api/groups/:id/sessions/latest
func (h *SessionHandler) Latest(c *gin.Context) {
	gid := c.Param("id")
	if !h.isMember(c, gid) {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	var sid, restaurant string
	var ends time.Time
	err := h.DB.QueryRow(c, `SELECT id, restaurant, ends_at FROM sessions
		WHERE group_id=$1 ORDER BY ends_at DESC LIMIT 1`, gid).Scan(&sid, &restaurant, &ends)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"session": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"session": gin.H{
		"id": sid, "restaurant": restaurant, "ends_at": ends, "closed": time.Now().After(ends),
	}})
}
