package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vigil/backend/internal/api/handlers"
	"github.com/vigil/backend/internal/api/middleware"
	"github.com/vigil/backend/internal/services"
	ws "github.com/vigil/backend/internal/websocket"
	jwtpkg "github.com/vigil/backend/pkg/jwt"
)

type Deps struct {
	DB            *pgxpool.Pool
	JWT           *jwtpkg.Manager
	Hub           *ws.Hub
	AuthService   *services.AuthService
	ServerService *services.ServerService
	MetricService *services.MetricService
}

func NewRouter(d Deps, allowedOrigins string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())

	r.Use(middleware.CORS(strings.Split(allowedOrigins, ",")))

	authH := handlers.NewAuthHandler(d.AuthService)
	serverH := handlers.NewServerHandler(d.ServerService)
	metricH := handlers.NewMetricHandler(d.MetricService)
	alertH := handlers.NewAlertHandler(d.DB)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "ws_clients": d.Hub.ConnectedCount()})
	})

	// WebSocket endpoint for frontend
	r.GET("/ws/dashboard", func(c *gin.Context) {
		clientID := c.Query("client_id")
		if clientID == "" {
			clientID = "anonymous"
		}
		d.Hub.ServeWS(c.Writer, c.Request, clientID)
	})

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}

		// Agent ingest endpoint — authenticated via agent_token in body
		v1.POST("/ingest", metricH.Ingest)

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.Auth(d.JWT))
		{
			servers := protected.Group("/servers")
			{
				servers.GET("", serverH.List)
				servers.POST("", middleware.RequireRole("admin", "editor"), serverH.Create)
				servers.GET("/:id", serverH.Get)
				servers.DELETE("/:id", middleware.RequireRole("admin"), serverH.Delete)
				servers.GET("/:id/metrics", serverH.GetMetrics)
				servers.GET("/:id/processes", serverH.GetProcesses)
				servers.GET("/:id/services", serverH.GetServices)
			}

			alerts := protected.Group("/alerts")
			{
				alerts.GET("", alertH.ListAlerts)
				alerts.PATCH("/:id/resolve", alertH.ResolveAlert)
				alerts.POST("/rules", middleware.RequireRole("admin", "editor"), alertH.CreateRule)
			}
		}
	}

	return r
}
