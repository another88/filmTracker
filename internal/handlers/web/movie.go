package web

import (
	"log"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/another/streamwait/internal/middleware"
	"github.com/another/streamwait/internal/models"
	"github.com/another/streamwait/internal/service"
	"github.com/another/streamwait/internal/views"
	"github.com/gofiber/fiber/v2"
)

type MovieHandler struct {
	movieService service.MovieService
}

func NewMovieHandler(movieService service.MovieService) *MovieHandler {
	return &MovieHandler{movieService: movieService}
}

func (h *MovieHandler) HomePage(c *fiber.Ctx) error {
	user, _ := c.Locals(middleware.UserContextKey).(*models.User)
	return render(c, views.HomePage(user))
}

func (h *MovieHandler) UpcomingPage(c *fiber.Ctx) error {
	user, _ := c.Locals(middleware.UserContextKey).(*models.User)

	upcomingMovies, upcomingTV, err := h.movieService.GetUpcomingReleases(c.Context())
	if err != nil {
		log.Printf("❌ upcoming releases error: %v", err)
		return render(c, views.UpcomingPage(user, nil, nil))
	}

	log.Printf("✅ Loaded %d upcoming movies, %d upcoming TV shows", len(upcomingMovies), len(upcomingTV))
	return render(c, views.UpcomingPage(user, upcomingMovies, upcomingTV))
}

// MoviesPage displays the movies section with tabs and filters
func (h *MovieHandler) MoviesPage(c *fiber.Ctx) error {
	user, _ := c.Locals(middleware.UserContextKey).(*models.User)
	
	tab := c.Query("tab", "trending")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}

	var movies []models.Movie
	var err error

	switch tab {
	case "upcoming":
		movies, err = h.movieService.GetUpcomingMovies(c.Context(), page)
	default:
		movies, err = h.movieService.GetTrendingMovies(c.Context(), page)
	}

	if err != nil {
		log.Printf("movies page error: %v", err)
		movies = []models.Movie{}
	}

	return render(c, views.MoviesPage(user, movies, tab, page))
}

// TVPage displays the TV series section with tabs and filters
func (h *MovieHandler) TVPage(c *fiber.Ctx) error {
	user, _ := c.Locals(middleware.UserContextKey).(*models.User)
	
	tab := c.Query("tab", "trending")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}

	var tvShows []models.Movie
	var err error

	switch tab {
	case "upcoming":
		tvShows, err = h.movieService.GetUpcomingTV(c.Context(), page)
	default:
		tvShows, err = h.movieService.GetTrendingTV(c.Context(), page)
	}

	if err != nil {
		log.Printf("tv page error: %v", err)
		tvShows = []models.Movie{}
	}

	return render(c, views.TVPage(user, tvShows, tab, page))
}

// MoviesFragment returns just the movie grid fragment for HTMX requests
func (h *MovieHandler) MoviesFragment(c *fiber.Ctx) error {
	tab := c.Query("tab", "trending")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}

	var movies []models.Movie
	var err error

	switch tab {
	case "upcoming":
		movies, err = h.movieService.GetUpcomingMovies(c.Context(), page)
	default:
		movies, err = h.movieService.GetTrendingMovies(c.Context(), page)
	}

	if err != nil {
		log.Printf("movies fragment error: %v", err)
		movies = []models.Movie{}
	}

	return render(c, views.MovieGridFragment(movies, tab, page))
}

// TVFragment returns just the TV grid fragment for HTMX requests
func (h *MovieHandler) TVFragment(c *fiber.Ctx) error {
	tab := c.Query("tab", "trending")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}

	var tvShows []models.Movie
	var err error

	switch tab {
	case "upcoming":
		tvShows, err = h.movieService.GetUpcomingTV(c.Context(), page)
	default:
		tvShows, err = h.movieService.GetTrendingTV(c.Context(), page)
	}

	if err != nil {
		log.Printf("tv fragment error: %v", err)
		tvShows = []models.Movie{}
	}

	return render(c, views.TVGridFragment(tvShows, tab, page))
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

func (h *MovieHandler) Search(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return render(c, views.SearchResults(nil))
	}

	movies, err := h.movieService.SearchMovies(c.Context(), query)
	if err != nil {
		log.Printf("search error: %v", err)
		return render(c, views.ErrorAlert("Ошибка поиска. Попробуйте позже."))
	}

	return render(c, views.SearchResults(movies))
}

func (h *MovieHandler) AddToWatchlist(c *fiber.Ctx) error {
	tmdbID := c.QueryInt("tmdb_id")
	if tmdbID == 0 {
		return render(c, views.ErrorAlert("Некорректный ID фильма"))
	}

	user, ok := c.Locals(middleware.UserContextKey).(*models.User)
	if !ok || user == nil {
		return render(c, views.ErrorAlert("Необходимо войти в аккаунт"))
	}

	mediaType := c.Query("type", "")

	if err := h.movieService.AddToWatchlistWithType(c.Context(), user.ID, tmdbID, mediaType); err != nil {
		log.Printf("add to watchlist error (tmdb_id=%d, type=%s): %v", tmdbID, mediaType, err)
		return render(c, views.ErrorAlert("Не удалось добавить в список"))
	}

	return render(c, views.AddedToWatchlist())
}

func (h *MovieHandler) RemoveFromWatchlist(c *fiber.Ctx) error {
	movieID := c.QueryInt("movie_id")
	if movieID == 0 {
		return render(c, views.ErrorAlert("Некорректный ID фильма"))
	}

	user, ok := c.Locals(middleware.UserContextKey).(*models.User)
	if !ok || user == nil {
		return render(c, views.ErrorAlert("Необходимо войти в аккаунт"))
	}

	if err := h.movieService.RemoveFromWatchlist(c.Context(), user.ID, movieID); err != nil {
		log.Printf("remove from watchlist error: %v", err)
		return render(c, views.ErrorAlert("Не удалось удалить из списка"))
	}

	return render(c, views.RemovedFromWatchlist())
}

func (h *MovieHandler) Watchlist(c *fiber.Ctx) error {
	user, ok := c.Locals(middleware.UserContextKey).(*models.User)
	if !ok || user == nil {
		return c.Redirect("/login")
	}

	movies, err := h.movieService.GetWatchlist(c.Context(), user.ID)
	if err != nil {
		log.Printf("watchlist error: %v", err)
		return render(c, views.WatchlistPage(user, nil))
	}

	return render(c, views.WatchlistPage(user, movies))
}

func (h *MovieHandler) MovieModal(c *fiber.Ctx) error {
	tmdbID, err := c.ParamsInt("tmdbID")
	if err != nil || tmdbID == 0 {
		return render(c, views.ErrorAlert("Некорректный ID фильма"))
	}

	mediaType := c.Query("type", "movie")

	movieData, cast, err := h.movieService.GetDetailsWithCast(c.Context(), tmdbID, mediaType)
	if err != nil {
		log.Printf("movie modal error for TMDB ID %d (type=%s): %v", tmdbID, mediaType, err)
		return render(c, views.ErrorAlert("Не удалось загрузить информацию о фильме"))
	}

	return render(c, views.MovieModal(*movieData, cast))
}

func render(c *fiber.Ctx, component templ.Component) error {
	c.Set("Content-Type", "text/html; charset=utf-8")
	return component.Render(c.Context(), c.Response().BodyWriter())
}
