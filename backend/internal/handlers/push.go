package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var (
	fcmOnce    sync.Once
	fcmTS      oauth2.TokenSource
	fcmProject string
)

// Loads the Firebase service account from FIREBASE_CREDENTIALS (JSON text)
// or from a file (FIREBASE_CREDENTIALS_FILE, default /etc/secrets/firebase.json).
func fcmInit() {
	fcmOnce.Do(func() {
		raw := []byte(os.Getenv("FIREBASE_CREDENTIALS"))
		if len(raw) == 0 {
			path := os.Getenv("FIREBASE_CREDENTIALS_FILE")
			if path == "" {
				path = "/etc/secrets/firebase.json"
			}
			raw, _ = os.ReadFile(path)
		}
		if len(raw) == 0 {
			log.Println("push: no Firebase credentials, notifications disabled")
			return
		}
		creds, err := google.CredentialsFromJSON(context.Background(), raw,
			"https://www.googleapis.com/auth/firebase.messaging")
		if err != nil {
			log.Printf("push: bad credentials: %v", err)
			return
		}
		fcmTS, fcmProject = creds.TokenSource, creds.ProjectID
		log.Printf("push: enabled for project %s", fcmProject)
	})
}

// POST /api/devices  {"token":"..."}
func (h *SessionHandler) RegisterDevice(c *gin.Context) {
	var r struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.DB.Exec(c, `INSERT INTO device_tokens(token,user_id) VALUES($1,$2)
		ON CONFLICT (token) DO UPDATE SET user_id=EXCLUDED.user_id, updated_at=now()`,
		r.Token, c.GetString("userID"))
	if err != nil {
		c.JSON(500, gin.H{"error": "could not save device"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Sends a push to every group member except `exclude`. Run it with `go`.
func (h *SessionHandler) notifyGroup(gid, exclude, title, body string, data map[string]string) {
	fcmInit()
	if fcmTS == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, err := h.DB.Query(ctx, `SELECT d.token FROM device_tokens d
		JOIN group_members m ON m.user_id = d.user_id
		WHERE m.group_id = $1 AND d.user_id <> $2`, gid, exclude)
	if err != nil {
		log.Printf("push: query: %v", err)
		return
	}
	var tokens []string
	for rows.Next() {
		var t string
		rows.Scan(&t)
		tokens = append(tokens, t)
	}
	rows.Close()
	if len(tokens) == 0 {
		return
	}

	tok, err := fcmTS.Token()
	if err != nil {
		log.Printf("push: auth: %v", err)
		return
	}
	url := "https://fcm.googleapis.com/v1/projects/" + fcmProject + "/messages:send"
	for _, t := range tokens {
		msg, _ := json.Marshal(gin.H{"message": gin.H{
			"token":        t,
			"notification": gin.H{"title": title, "body": body},
			"data":         data,
			"android":      gin.H{"priority": "high"},
		}})
		req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(msg))
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Printf("push: send: %v", err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound { // app uninstalled / token expired
			h.DB.Exec(ctx, `DELETE FROM device_tokens WHERE token=$1`, t)
		} else if resp.StatusCode != http.StatusOK {
			log.Printf("push: FCM returned %d", resp.StatusCode)
		}
	}
}