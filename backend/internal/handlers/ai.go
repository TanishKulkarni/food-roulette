package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AIHandler struct{}

type dish struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// POST /api/suggest  {"restaurant":"Pizza Hut","preferences":"spicy, veg"}
func (h *AIHandler) Suggest(c *gin.Context) {
	var r struct {
		Restaurant  string `json:"restaurant" binding:"required"`
		Preferences string `json:"preferences"`
	}
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	key := os.Getenv("GROQ_API_KEY")
	if key == "" {
		c.JSON(500, gin.H{"error": "GROQ_API_KEY not set on server"})
		return
	}
	model := os.Getenv("GROQ_MODEL")
	if model == "" {
		model = "qwen/qwen3.8-27b"
	}

	prompt := fmt.Sprintf(`Suggest exactly 5 popular dishes a group could order at "%s".
Preferences: %s.
Reply ONLY with JSON like {"dishes":[{"name":"...","reason":"one short sentence"}]}`,
		r.Restaurant, orDefault(r.Preferences, "none"))

	body, _ := json.Marshal(gin.H{
		"model":           model,
		"temperature":     0.7,
		"response_format": gin.H{"type": "json_object"},
		"messages": []gin.H{
			{"role": "system", "content": "You are a helpful food recommender. Always reply with valid JSON."},
			{"role": "user", "content": prompt},
		},
	})
	req, _ := http.NewRequestWithContext(c, "POST",
		"https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI service unreachable"})
		return
	}
	defer resp.Body.Close()

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	if out.Error != nil || len(out.Choices) == 0 {
		msg := "AI returned no answer"
		if out.Error != nil {
			msg = out.Error.Message
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": msg})
		return
	}

	var parsed struct {
		Dishes []dish `json:"dishes"`
	}
	if err := json.Unmarshal([]byte(out.Choices[0].Message.Content), &parsed); err != nil || len(parsed.Dishes) == 0 {
		c.JSON(http.StatusBadGateway, gin.H{"error": "AI reply was not valid, try again"})
		return
	}
	if len(parsed.Dishes) > 5 {
		parsed.Dishes = parsed.Dishes[:5]
	}
	for i := range parsed.Dishes {
		parsed.Dishes[i].Name = strings.TrimSpace(parsed.Dishes[i].Name)
	}
	c.JSON(http.StatusOK, gin.H{"dishes": parsed.Dishes})
}

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}
