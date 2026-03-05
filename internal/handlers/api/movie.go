package api

import (
	"log"
	"strconv"
	"strings"

	"github.com/another/streamwait/internal/middleware"
	"github.com/another/streamwait/internal/models"
	"github.com/another/streamwait/internal/service"
	"github.com/gofiber/fiber/v2"
)

type MovieHandler struct {
	movieService service.MovieService
}

func NewMovieHandler(movieService service.MovieService) *MovieHandler {
	return &MovieHandler{movieService: movieService}
}

func (h *MovieHandler) Search(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "query parameter 'q' is required",
		})
	}

	movies, err := h.movieService.SearchMovies(c.Context(), query)
	if err != nil {
		log.Printf("api search error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to search movies",
		})
	}

	return c.JSON(fiber.Map{
		"data":  movies,
		"count": len(movies),
	})
}

func (h *MovieHandler) Upcoming(c *fiber.Ctx) error {
	upcomingMovies, upcomingTV, err := h.movieService.GetUpcomingReleases(c.Context())
	if err != nil {
		log.Printf("api upcoming error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load upcoming releases",
		})
	}

	moviesLimit := c.QueryInt("movies_limit")
	if moviesLimit > 0 && moviesLimit < len(upcomingMovies) {
		upcomingMovies = upcomingMovies[:moviesLimit]
	}

	tvLimit := c.QueryInt("tv_limit")
	if tvLimit > 0 && tvLimit < len(upcomingTV) {
		upcomingTV = upcomingTV[:tvLimit]
	}

	return c.JSON(fiber.Map{
		"movies":       upcomingMovies,
		"movies_count": len(upcomingMovies),
		"tv":           upcomingTV,
		"tv_count":     len(upcomingTV),
	})
}

// GetPopularMovies returns popular movies with optional filters
func (h *MovieHandler) GetPopularMovies(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	studioIDs := parseIntSlice(c.Query("studios"))
	streamingIDs := parseIntSlice(c.Query("streaming"))
	sortBy := c.Query("sort", "popularity.desc")

	var movies []models.Movie
	var err error

	if len(studioIDs) > 0 || len(streamingIDs) > 0 {
		filters := service.MovieFilters{
			StudioIDs:    studioIDs,
			StreamingIDs: streamingIDs,
			SortBy:       sortBy,
			Page:         page,
		}
		movies, err = h.movieService.GetMoviesByFilters(c.Context(), filters)
	} else {
		movies, err = h.movieService.GetPopularMovies(c.Context(), page)
	}

	if err != nil {
		log.Printf("api popular movies error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load popular movies",
		})
	}

	return c.JSON(fiber.Map{
		"data":  movies,
		"count": len(movies),
	})
}

// GetPopularTV returns popular TV shows with optional filters
func (h *MovieHandler) GetPopularTV(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	studioIDs := parseIntSlice(c.Query("studios"))
	streamingIDs := parseIntSlice(c.Query("streaming"))
	sortBy := c.Query("sort", "popularity.desc")

	var tvShows []models.Movie
	var err error

	if len(studioIDs) > 0 || len(streamingIDs) > 0 {
		filters := service.TVFilters{
			StudioIDs:    studioIDs,
			StreamingIDs: streamingIDs,
			SortBy:       sortBy,
			Page:         page,
		}
		tvShows, err = h.movieService.GetTVByFilters(c.Context(), filters)
	} else {
		tvShows, err = h.movieService.GetPopularTV(c.Context(), page)
	}

	if err != nil {
		log.Printf("api popular tv error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load popular TV shows",
		})
	}

	return c.JSON(fiber.Map{
		"data":  tvShows,
		"count": len(tvShows),
	})
}

// GetTrendingMovies returns trending movies
func (h *MovieHandler) GetTrendingMovies(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	movies, err := h.movieService.GetTrendingMovies(c.Context(), page)
	if err != nil {
		log.Printf("api trending movies error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load trending movies",
		})
	}

	return c.JSON(fiber.Map{
		"data":  movies,
		"count": len(movies),
	})
}

// GetTrendingTV returns trending TV shows
func (h *MovieHandler) GetTrendingTV(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	tvShows, err := h.movieService.GetTrendingTV(c.Context(), page)
	if err != nil {
		log.Printf("api trending tv error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load trending TV shows",
		})
	}

	return c.JSON(fiber.Map{
		"data":  tvShows,
		"count": len(tvShows),
	})
}

// GetUpcomingMovies returns upcoming movies
func (h *MovieHandler) GetUpcomingMovies(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	movies, err := h.movieService.GetUpcomingMovies(c.Context(), page)
	if err != nil {
		log.Printf("api upcoming movies error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load upcoming movies",
		})
	}

	return c.JSON(fiber.Map{
		"data":  movies,
		"count": len(movies),
	})
}

// GetUpcomingTV returns upcoming TV shows
func (h *MovieHandler) GetUpcomingTV(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	tvShows, err := h.movieService.GetUpcomingTV(c.Context(), page)
	if err != nil {
		log.Printf("api upcoming tv error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load upcoming TV shows",
		})
	}

	return c.JSON(fiber.Map{
		"data":  tvShows,
		"count": len(tvShows),
	})
}

// GetStudios returns list of production studios
func (h *MovieHandler) GetStudios(c *fiber.Ctx) error {
	studios, err := h.movieService.GetStudios(c.Context())
	if err != nil {
		log.Printf("api studios error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load studios",
		})
	}

	return c.JSON(fiber.Map{
		"data":  studios,
		"count": len(studios),
	})
}

// GetStreamingServices returns list of streaming services
func (h *MovieHandler) GetStreamingServices(c *fiber.Ctx) error {
	services, err := h.movieService.GetStreamingServices(c.Context())
	if err != nil {
		log.Printf("api streaming services error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to load streaming services",
		})
	}

	return c.JSON(fiber.Map{
		"data":  services,
		"count": len(services),
	})
}

func parseIntSlice(s string) []int {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			result = append(result, n)
		}
	}
	return result
}

func (h *MovieHandler) AddToWatchlist(c *fiber.Ctx) error {
	type request struct {
		TMDBID int `json:"tmdb_id"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.TMDBID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "tmdb_id is required",
		})
	}

	user, ok := c.Locals(middleware.UserContextKey).(*models.User)
	if !ok || user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "authentication required",
		})
	}

	if err := h.movieService.AddToWatchlist(c.Context(), user.ID, req.TMDBID); err != nil {
		log.Printf("api add to watchlist error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to add to watchlist",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "added to watchlist",
	})
}

func (h *MovieHandler) RemoveFromWatchlist(c *fiber.Ctx) error {
	movieID := c.QueryInt("movie_id")
	if movieID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "movie_id is required",
		})
	}

	user, ok := c.Locals(middleware.UserContextKey).(*models.User)
	if !ok || user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "authentication required",
		})
	}

	if err := h.movieService.RemoveFromWatchlist(c.Context(), user.ID, movieID); err != nil {
		log.Printf("api remove from watchlist error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to remove from watchlist",
		})
	}

	return c.JSON(fiber.Map{
		"message": "removed from watchlist",
	})
}

func (h *MovieHandler) GetWatchlist(c *fiber.Ctx) error {
	user, ok := c.Locals(middleware.UserContextKey).(*models.User)
	if !ok || user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "authentication required",
		})
	}

	movies, err := h.movieService.GetWatchlist(c.Context(), user.ID)
	if err != nil {
		log.Printf("api watchlist error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get watchlist",
		})
	}

	return c.JSON(fiber.Map{
		"data":  movies,
		"count": len(movies),
	})
}
