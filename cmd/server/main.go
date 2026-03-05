package main

import (
	"log"

	"github.com/another/streamwait/internal/config"
	"github.com/another/streamwait/internal/database"
	apiHandlers "github.com/another/streamwait/internal/handlers/api"
	webHandlers "github.com/another/streamwait/internal/handlers/web"
	"github.com/another/streamwait/internal/middleware"
	"github.com/another/streamwait/internal/repository"
	"github.com/another/streamwait/internal/service"
	"github.com/another/streamwait/internal/tmdb"
	"github.com/another/streamwait/internal/views"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Connect to database
	pool, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("✅ Connected to PostgreSQL")

	// Initialize repositories
	movieRepo := repository.NewMovieRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	sessionRepo := repository.NewSessionRepository(pool)

	// Initialize external clients
	tmdbClient := tmdb.NewClient(cfg.TMDBApiKey, cfg.TMDBBaseURL)

	// Initialize services
	movieService := service.NewMovieService(movieRepo, tmdbClient)
	authService := service.NewAuthService(userRepo, sessionRepo, service.GoogleConfig{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
	})

	// Initialize handlers
	webMovieHandler := webHandlers.NewMovieHandler(movieService)
	webAuthHandler := webHandlers.NewAuthHandler(authService)
	apiMovieHandler := apiHandlers.NewMovieHandler(movieService)
	apiAuthHandler := apiHandlers.NewAuthHandler(authService)

	// Setup Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "StreamWait",
		ErrorHandler: customErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,DELETE,PUT",
	}))

	// Static files
	app.Static("/static", "./static")

	// Auth routes (public)
	app.Get("/login", webAuthHandler.LoginPage)
	app.Post("/login", webAuthHandler.Login)
	app.Get("/register", webAuthHandler.RegisterPage)
	app.Post("/register", webAuthHandler.Register)
	app.Get("/auth/google/callback", webAuthHandler.GoogleCallback)
	app.Get("/logout", webAuthHandler.Logout)

	// Web routes (HTMX/Templ) — public with optional auth
	app.Get("/", middleware.AuthOptional(authService), webMovieHandler.HomePage)
	app.Get("/upcoming", middleware.AuthOptional(authService), webMovieHandler.UpcomingPage)
	app.Get("/search", middleware.AuthOptional(authService), webMovieHandler.Search)
	app.Get("/movie/:tmdbID/modal", middleware.AuthOptional(authService), webMovieHandler.MovieModal)
	
	// New Movies and TV section routes
	app.Get("/movies", middleware.AuthOptional(authService), webMovieHandler.MoviesPage)
	app.Get("/movies/fragment", middleware.AuthOptional(authService), webMovieHandler.MoviesFragment)
	app.Get("/tv", middleware.AuthOptional(authService), webMovieHandler.TVPage)
	app.Get("/tv/fragment", middleware.AuthOptional(authService), webMovieHandler.TVFragment)

	// Web routes — require auth
	app.Post("/watchlist/add", middleware.AuthRequired(authService), webMovieHandler.AddToWatchlist)
	app.Delete("/watchlist/remove", middleware.AuthRequired(authService), webMovieHandler.RemoveFromWatchlist)
	app.Get("/watchlist", middleware.AuthRequired(authService), webMovieHandler.Watchlist)

	// API auth routes (public)
	apiV1 := app.Group("/api/v1")
	apiV1.Post("/auth/register", apiAuthHandler.Register)
	apiV1.Post("/auth/login", apiAuthHandler.Login)
	apiV1.Post("/auth/google", apiAuthHandler.GoogleAuth)
	apiV1.Get("/auth/me", apiAuthHandler.Me)
	apiV1.Post("/auth/logout", apiAuthHandler.Logout)

	// API routes — public
	apiV1.Get("/search", apiMovieHandler.Search)
	apiV1.Get("/upcoming", apiMovieHandler.Upcoming)
	
	// New API routes for Movies and TV sections
	apiV1.Get("/movies/popular", apiMovieHandler.GetPopularMovies)
	apiV1.Get("/movies/trending", apiMovieHandler.GetTrendingMovies)
	apiV1.Get("/movies/upcoming", apiMovieHandler.GetUpcomingMovies)
	apiV1.Get("/tv/popular", apiMovieHandler.GetPopularTV)
	apiV1.Get("/tv/trending", apiMovieHandler.GetTrendingTV)
	apiV1.Get("/tv/upcoming", apiMovieHandler.GetUpcomingTV)
	apiV1.Get("/studios", apiMovieHandler.GetStudios)
	apiV1.Get("/streaming-services", apiMovieHandler.GetStreamingServices)

	// API routes — require auth
	apiV1Auth := apiV1.Group("", middleware.AuthRequired(authService))
	apiV1Auth.Get("/watchlist", apiMovieHandler.GetWatchlist)
	apiV1Auth.Post("/watchlist", apiMovieHandler.AddToWatchlist)
	apiV1Auth.Delete("/watchlist", apiMovieHandler.RemoveFromWatchlist)

	// Start server
	log.Printf("🚀 StreamWait starting on port %s", cfg.ServerPort)
	if err := app.Listen(":" + cfg.ServerPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	// Check if it's an API request
	if len(c.Path()) > 4 && c.Path()[:5] == "/api/" {
		return c.Status(code).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Set("Content-Type", "text/html; charset=utf-8")
	return views.ErrorPage(code, err.Error()).Render(c.Context(), c.Response().BodyWriter())
}
