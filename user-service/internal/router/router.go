package router

import (
	"database/sql"

	"github.com/eThiqa/back/user-service/internal/client"
	"github.com/eThiqa/back/user-service/internal/handlers"
	"github.com/eThiqa/back/user-service/internal/middleware"
	"github.com/eThiqa/back/user-service/internal/repository"
	"github.com/gin-gonic/gin"
)

// Setup creates the Gin engine with all routes wired.
func Setup(db *sql.DB, authClient *client.AuthClient) *gin.Engine {
	r := gin.New()

	// ── Global middleware ─────────────────────────────────────────────
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// ── Repositories ─────────────────────────────────────────────────
	profileRepo := repository.NewProfileRepository(db)
	oeRepo := repository.NewOERepository(db)
	scRepo := repository.NewSCRepository(db)
	commissionRepo := repository.NewCommissionRepository(db)

	// ── Handlers ─────────────────────────────────────────────────────
	healthH := handlers.NewHealthHandler(authClient)
	profileH := handlers.NewProfileHandler(profileRepo)
	oeH := handlers.NewOEHandler(oeRepo, profileRepo)
	scH := handlers.NewSCHandler(scRepo, profileRepo)
	commissionH := handlers.NewCommissionHandler(commissionRepo)
	adminH := handlers.NewAdminHandler(profileRepo, oeRepo, scRepo)

	// ── Routes ───────────────────────────────────────────────────────
	// The gateway forwards /users/* to this service.
	// Internally we use /users as the base group.
	users := r.Group("/users")
	{
		// ── Public (no gateway auth) ─────────────────────────────
		users.GET("/health", healthH.Health)

		// ── Internal (service-to-service, called by auth-svc after signup) ──
		// Protected by gateway auth but no role check needed.
		users.POST("/profile", middleware.GatewayAuth(), profileH.CreateProfile)

		// ── Authenticated routes ─────────────────────────────────
		auth := users.Group("", middleware.GatewayAuth())
		{
			// Profile (any authenticated user)
			auth.GET("/profile/me", profileH.GetMyProfile)
			auth.PUT("/profile/me", profileH.UpdateProfile)
			auth.GET("/profile/:id", middleware.RequireSelfOrAdmin(), profileH.GetProfile)

			// Opérateur Économique
			auth.GET("/oe/profile", oeH.GetMyOE)
			auth.PUT("/oe/profile", oeH.UpdateMyOE)

			// Service Contractant
			auth.GET("/sc/profile", scH.GetMySC)
			auth.PUT("/sc/profile", scH.UpdateMySC)

			// Commission (self)
			auth.GET("/commission/me", commissionH.GetMyMemberships)
		}

		// ── Admin routes ─────────────────────────────────────────
		admin := users.Group("/admin", middleware.GatewayAuth(), middleware.RequireRole("admin"))
		{
			admin.GET("/list", adminH.ListUsers)
			admin.GET("/search", adminH.SearchUsers)
			admin.GET("/:id", adminH.GetUser)
			admin.PUT("/:id/verify", adminH.VerifyUser)
			admin.PUT("/:id/role", adminH.ChangeRole)
			admin.DELETE("/:id", adminH.DeactivateUser)

			// Admin can view any OE/SC detail
			admin.GET("/oe/:id", oeH.GetOEByID)
			admin.GET("/sc/:id", scH.GetSCByID)

			// Commission management
			admin.POST("/commission", commissionH.CreateMember)
			admin.GET("/commission", commissionH.ListByType)
			admin.PUT("/commission/:id", commissionH.UpdateMember)
			admin.DELETE("/commission/:id", commissionH.DeleteMember)
		}
	}

	return r
}
