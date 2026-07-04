package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/aryan/notion/internal/adapter/http/handler"
	"github.com/aryan/notion/internal/adapter/http/middleware"
)

func NewRouter(
	healthHandler    *handler.HealthHandler,
	authHandler      *handler.AuthHandler,
	workspaceHandler *handler.WorkspaceHandler,
	pageHandler      *handler.PageHandler,
	blockHandler     *handler.BlockHandler,
	uploadHandler    *handler.UploadHandler,
	jwtSecret        string,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.Logger)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(r chi.Router) {
		// --- Public ---
		r.Get("/healthz", healthHandler.Handle)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/magic-link", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotImplemented)
			})
		})

		// --- Protected (JWT required) ---
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(jwtSecret))

			// Workspaces
			r.Post("/workspaces", workspaceHandler.Create)
			r.Get("/workspaces", workspaceHandler.List)

			// Pages — scoped under a workspace
			r.Post("/workspaces/{workspaceID}/pages", pageHandler.Create)
			r.Get("/workspaces/{workspaceID}/pages", pageHandler.List)

			// Individual page (get with blocks, delete)
			r.Get("/pages/{pageID}", pageHandler.Get)
			r.Delete("/pages/{pageID}", pageHandler.Delete)

			// Operations — every block edit goes through this endpoint
			r.Post("/pages/{pageID}/operations", blockHandler.ApplyOperation)

			// File uploads — returns a presigned URL; bytes bypass this server
			r.Post("/uploads", uploadHandler.Create)
		})
	})

	return r
}
