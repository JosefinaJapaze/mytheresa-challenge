package server

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/mytheresa/go-hiring-challenge/app/catalog"
	"github.com/mytheresa/go-hiring-challenge/app/categories"
	"github.com/mytheresa/go-hiring-challenge/app/config"
	"github.com/mytheresa/go-hiring-challenge/docs"
	"github.com/mytheresa/go-hiring-challenge/repository"
	"gorm.io/gorm"
)

const shutdownTimeout = 10 * time.Second

type Server struct {
	httpServer *http.Server
	closeDB    func() error
}

func New(cfg config.Config, db *gorm.DB, closeDB func() error) (*Server, error) {
	catalogHandler := catalog.NewCatalogHandler(repository.NewProductsRepository(db))
	categoriesHandler := categories.NewCategoriesHandler(repository.NewCategoriesRepository(db))

	mux := http.NewServeMux()
	registerRoutes(mux, catalogHandler, categoriesHandler)

	return &Server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf("%s:%s", cfg.HTTPHost, cfg.HTTPPort),
			Handler: mux,
		},
		closeDB: closeDB,
	}, nil
}

func registerRoutes(mux *http.ServeMux, catalogHandler *catalog.CatalogHandler, categoriesHandler *categories.CategoriesHandler) {
	mux.HandleFunc("GET /catalog/{code}", catalogHandler.HandleGetByCode)
	mux.HandleFunc("GET /catalog", catalogHandler.HandleGet)
	mux.HandleFunc("GET /categories", categoriesHandler.HandleGet)
	mux.HandleFunc("POST /categories", categoriesHandler.HandlePost)

	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(docs.OpenAPISpec)
	})

	swaggerUI, err := fs.Sub(docs.SwaggerUI, "swagger")
	if err != nil {
		panic(fmt.Sprintf("load swagger ui: %v", err))
	}
	mux.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(http.FS(swaggerUI))))
}

func (s *Server) Run(ctx context.Context) error {
	defer s.closeDB()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Starting server on http://%s", s.httpServer.Addr)
		errCh <- s.httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}

		log.Println("Server stopped gracefully")
		return nil
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return fmt.Errorf("listen and serve: %w", err)
	}
}
