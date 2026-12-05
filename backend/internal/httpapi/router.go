package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/oficina-mecanica/web/internal/config"
	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func NewRouter(cfg config.Config, db *mongo.Database, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.CORSAllowedOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Repos
	userRepo := repository.NewUserRepository(db)
	clientRepo := repository.NewClientRepository(db)
	vehicleRepo := repository.NewVehicleRepository(db)
	productRepo := repository.NewProductRepository(db)
	serviceRepo := repository.NewServiceRepository(db)
	woRepo := repository.NewWorkOrderRepository(db)
	cashRepo := repository.NewCashRepository(db)
	stockRepo := repository.NewStockRepository(db)
	auditRepo := repository.NewAuditRepository(db)

	// Indexes (best-effort)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = userRepo.EnsureIndexes(ctx)
		_ = clientRepo.EnsureIndexes(ctx)
	}()

	// Services
	authSvc := service.NewAuthService(userRepo)
	_ = authSvc.BootstrapOwner(context.Background())
	woSvc := service.NewWorkOrderService(woRepo, cashRepo, productRepo, stockRepo, auditRepo)

	// Handlers
	authH := NewAuthHandler(authSvc)
	clientH := NewClientHandler(clientRepo)
	vehicleH := NewVehicleHandler(vehicleRepo)
	productH := NewProductHandler(productRepo)
	serviceH := NewServiceHandler(serviceRepo)
	woH := NewWorkOrderHandler(woRepo, woSvc)
	cashH := NewCashHandler(cashRepo)
	dashH := NewDashboardHandler(db)

	// audit hook simple
	_ = auditRepo

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Client().Ping(ctx, nil); err != nil {
			writeJSON(w, 503, map[string]any{"status": "error"})
			return
		}
		writeJSON(w, 200, map[string]any{"status": "ready"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, 200, map[string]any{"name": "oficina-mecanica-api", "version": "v1"})
		})

		// Auth
		r.Post("/auth/login", authH.Login)
		r.Post("/auth/logout", authH.Logout)
		r.Group(func(r chi.Router) {
			r.Use(RequireAuth(authSvc))
			r.Get("/auth/me", authH.Me)

			// Users (owner) - minimal
			r.With(RequireRole("owner")).Get("/users", func(w http.ResponseWriter, r *http.Request) {
				users, err := authSvc.ListUsers(r.Context())
				if err != nil {
					writeDomainError(w, err)
					return
				}
				out := make([]map[string]any, 0, len(users))
				for _, u := range users {
					out = append(out, sanitizeUser(u))
				}
				writeJSON(w, 200, map[string]any{"data": out})
			})
			r.With(RequireRole("owner")).Post("/users", func(w http.ResponseWriter, r *http.Request) {
				var body struct{ Name, Email, Password, Role string }
				if err := decodeJSON(r, &body); err != nil {
					writeError(w, 400, "INVALID_JSON", "JSON inválido", nil)
					return
				}
				u, err := authSvc.CreateUser(r.Context(), body.Name, body.Email, body.Password, body.Role)
				if err != nil {
					writeDomainError(w, err)
					return
				}
				writeJSON(w, 201, map[string]any{"data": sanitizeUser(u)})
			})

			// Clients
			r.Get("/clients", clientH.List)
			r.Post("/clients", clientH.Create)
			r.Get("/clients/{id}", clientH.Get)
			r.Put("/clients/{id}", clientH.Update)
			r.Delete("/clients/{id}", clientH.Delete)

			// Vehicles
			r.Get("/vehicles", vehicleH.List)
			r.Post("/vehicles", vehicleH.Create)
			r.Get("/vehicles/{id}", vehicleH.Get)
			r.Put("/vehicles/{id}", vehicleH.Update)
			r.Delete("/vehicles/{id}", vehicleH.Delete)

			// Products
			r.Get("/products", productH.List)
			r.Post("/products", productH.Create)
			r.Get("/products/{id}", productH.Get)
			r.Put("/products/{id}", productH.Update)
			r.Delete("/products/{id}", productH.Delete)

			// Services
			r.Get("/services", serviceH.List)
			r.Post("/services", serviceH.Create)
			r.Get("/services/{id}", serviceH.Get)
			r.Put("/services/{id}", serviceH.Update)
			r.Delete("/services/{id}", serviceH.Delete)

			// Work Orders
			r.Get("/work-orders", woH.List)
			r.Post("/work-orders", woH.Create)
			r.Get("/work-orders/{id}", woH.Get)
			r.Put("/work-orders/{id}", woH.Update)
			r.Patch("/work-orders/{id}/status", woH.ChangeStatus)
			r.Delete("/work-orders/{id}", woH.Delete)

			// Dashboard
			r.Get("/dashboard/summary", dashH.Summary)

			// Audit
			r.With(RequireRole("owner")).Get("/audit-logs", func(w http.ResponseWriter, r *http.Request) {
				items, err := auditRepo.List(r.Context(), r.URL.Query().Get("entity"))
				if err != nil {
					writeDomainError(w, err)
					return
				}
				writeJSON(w, 200, map[string]any{"data": items})
			})

			// Cash
			r.Get("/cash-registers/current", cashH.Current)
			r.Post("/cash-registers/open", cashH.Open)
			r.Get("/cash-registers", cashH.List)
			r.Post("/cash-registers/{id}/close", cashH.Close)
			r.Get("/cash-registers/{id}/movements", cashH.ListMovements)
			r.Post("/cash-registers/{id}/movements", cashH.AddMovement)
			r.Put("/cash-movements/{movementId}", cashH.UpdateMovement)
			r.Delete("/cash-movements/{movementId}", cashH.DeleteMovement)
		})
	})

	_ = logger
	return r
}
