package router

import (
	"github.com/TanishKulkarni/food-roulette/backend/internal/auth"
	"github.com/TanishKulkarni/food-roulette/backend/internal/handlers"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(db *pgxpool.Pool, secret string) *gin.Engine {
	r := gin.Default()
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	ah := &handlers.AuthHandler{DB: db, Secret: secret}
	r.POST("/auth/register", ah.Register)
	r.POST("/auth/login", ah.Login)

	api := r.Group("/api", auth.Middleware(secret))
	api.GET("/me", handlers.Me)

	gh := &handlers.GroupHandler{DB: db}
	api.POST("/groups", gh.Create)
	api.POST("/groups/join", gh.Join)
	api.GET("/groups", gh.Mine)
	api.GET("/groups/:id/members", gh.Members)

	sh := &handlers.SessionHandler{DB: db}
	api.POST("/groups/:id/sessions", sh.Create)
	api.GET("/sessions/:id", sh.Get)
	api.POST("/sessions/:id/vote", sh.Vote)
	api.GET("/sessions/:id/results", sh.Results)
	api.GET("/groups/:id/sessions/latest", sh.Latest)
	api.POST("/devices", sh.RegisterDevice)

	ai := &handlers.AIHandler{}
	api.POST("/suggest", ai.Suggest)
	return r
}
