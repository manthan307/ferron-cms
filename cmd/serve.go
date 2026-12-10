package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/manthan307/ferron/internal/config"
	"github.com/manthan307/ferron/internal/database"
	"github.com/manthan307/ferron/internal/logger"
	"github.com/manthan307/ferron/internal/responses"
	"github.com/spf13/cobra"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the CMS server",
	Run: func(cmd *cobra.Command, args []string) {
		serve()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serveCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serveCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func serve() {
	ctx := context.Background()
	log := logger.Init()

	cfg, err := config.Load()

	if err != nil {
		log.Error(fmt.Sprintf("Error: %s", err))
	}

	pool, err := database.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error(err.Error())
		os.Exit(0)
	}
	defer pool.Close()

	log.Info("Connected to database....")

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(60 * time.Second))

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		responses.JSON(w, http.StatusOK, "OK")
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: router,
	}

	go func() {
		log.Info(fmt.Sprintf("Server listing on :%s", cfg.Port))
		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Error(fmt.Sprintf("Error starting the server: %v", err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error(fmt.Sprintf("Server shutdown error: %v", err))
	}
}
