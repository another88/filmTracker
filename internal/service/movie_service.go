package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/another/streamwait/internal/models"
	"github.com/another/streamwait/internal/repository"
	"github.com/another/streamwait/internal/tmdb"
)

type MovieService interface {
	SearchMovies(ctx context.Context, query string) ([]models.Movie, error)
	GetMovieDetails(ctx context.Context, tmdbID int) (*models.Movie, error)
	GetDetailsWithCast(ctx context.Context, tmdbID int, mediaType string) (*models.Movie, []tmdb.CastMember, error)
	GetUpcomingReleases(ctx context.Context) ([]models.Movie, []models.Movie, error)
	AddToWatchlist(ctx context.Context, userID int, tmdbID int) error
	AddToWatchlistWithType(ctx context.Context, userID int, tmdbID int, mediaType string) error
	RemoveFromWatchlist(ctx context.Context, userID int, movieID int) error
	GetWatchlist(ctx context.Context, userID int) ([]models.Movie, error)
	IsInWatchlist(ctx context.Context, userID int, movieID int) (bool, error)
	
	// New methods for movies/TV sections
	GetPopularMovies(ctx context.Context, page int) ([]models.Movie, error)
	GetPopularTV(ctx context.Context, page int) ([]models.Movie, error)
	GetTrendingMovies(ctx context.Context, page int) ([]models.Movie, error)
	GetTrendingTV(ctx context.Context, page int) ([]models.Movie, error)
	GetUpcomingMovies(ctx context.Context, page int) ([]models.Movie, error)
	GetUpcomingTV(ctx context.Context, page int) ([]models.Movie, error)
	GetMoviesByFilters(ctx context.Context, filters MovieFilters) ([]models.Movie, error)
	GetTVByFilters(ctx context.Context, filters TVFilters) ([]models.Movie, error)
	GetStudios(ctx context.Context) ([]models.ProductionCompany, error)
	GetStreamingServices(ctx context.Context) ([]tmdb.StreamingService, error)
}

type MovieFilters struct {
	StudioIDs    []int
	StreamingIDs []int
	SortBy       string
	Page         int
}

type TVFilters struct {
	StudioIDs    []int
	StreamingIDs []int
	SortBy       string
	Page         int
}

type movieService struct {
	repo       repository.MovieRepository
	tmdbClient tmdb.Client
}

func NewMovieService(repo repository.MovieRepository, tmdbClient tmdb.Client) MovieService {
	return &movieService{
		repo:       repo,
		tmdbClient: tmdbClient,
	}
}

func (s *movieService) SearchMovies(ctx context.Context, query string) ([]models.Movie, error) {
	if query == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}

	movies, err := s.tmdbClient.SearchMulti(query)
	if err != nil {
		return nil, fmt.Errorf("search movies: %w", err)
	}

	// Cache results in DB
	for i, movie := range movies {
		existing, err := s.repo.GetByTMDBID(ctx, movie.TMDBID)
		if err == nil && existing != nil {
			movies[i].ID = existing.ID
			continue
		}

		created, err := s.repo.Create(ctx, &movie)
		if err != nil {
			log.Printf("warning: failed to cache movie %d: %v", movie.TMDBID, err)
			continue
		}
		movies[i].ID = created.ID
	}

	return movies, nil
}

func (s *movieService) GetMovieDetails(ctx context.Context, tmdbID int) (*models.Movie, error) {
	// Try to get from cache first
	movie, err := s.repo.GetByTMDBID(ctx, tmdbID)
	if err == nil && movie != nil {
		return movie, nil
	}

	// Fetch from TMDB
	movie, err = s.tmdbClient.GetMovieDetails(tmdbID)
	if err != nil {
		return nil, fmt.Errorf("get movie details: %w", err)
	}

	// Cache in DB
	cached, err := s.repo.Create(ctx, movie)
	if err != nil {
		log.Printf("warning: failed to cache movie %d: %v", tmdbID, err)
		return movie, nil
	}

	return cached, nil
}

func (s *movieService) GetDetailsWithCast(ctx context.Context, tmdbID int, mediaType string) (*models.Movie, []tmdb.CastMember, error) {
	var movie *models.Movie
	var err error

	if mediaType == "tv" {
		movie, err = s.tmdbClient.GetTVDetails(tmdbID)
	} else {
		movie, err = s.tmdbClient.GetMovieDetails(tmdbID)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get details: %w", err)
	}

	// Upsert into DB with correct media_type (fixes stale cache with wrong type)
	if cached, cacheErr := s.repo.Create(ctx, movie); cacheErr == nil {
		movie = cached
	}

	cast, err := s.tmdbClient.GetCredits(tmdbID, mediaType)
	if err != nil {
		log.Printf("warning: failed to get credits for %d: %v", tmdbID, err)
		cast = nil
	}

	return movie, cast, nil
}

func (s *movieService) GetUpcomingReleases(ctx context.Context) ([]models.Movie, []models.Movie, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	to := from.AddDate(0, 6, 0)

	type result struct {
		movies []models.Movie
		err    error
	}

	moviesCh := make(chan result, 1)
	tvCh := make(chan result, 1)

	go func() {
		m, err := s.tmdbClient.GetUpcomingMovies(from, to)
		moviesCh <- result{m, err}
	}()
	go func() {
		tv, err := s.tmdbClient.GetUpcomingTV(from, to)
		tvCh <- result{tv, err}
	}()

	mr := <-moviesCh
	tvr := <-tvCh

	if mr.err != nil {
		return nil, nil, fmt.Errorf("get upcoming movies: %w", mr.err)
	}
	if tvr.err != nil {
		return nil, nil, fmt.Errorf("get upcoming tv: %w", tvr.err)
	}

	return mr.movies, tvr.movies, nil
}

func (s *movieService) AddToWatchlist(ctx context.Context, userID int, tmdbID int) error {
	return s.addToWatchlistWithType(ctx, userID, tmdbID, "")
}

func (s *movieService) AddToWatchlistWithType(ctx context.Context, userID int, tmdbID int, mediaType string) error {
	return s.addToWatchlistWithType(ctx, userID, tmdbID, mediaType)
}

func (s *movieService) addToWatchlistWithType(ctx context.Context, userID int, tmdbID int, mediaType string) error {
	// Always fetch fresh data from TMDB when mediaType is known, to ensure correct media_type in DB
	if mediaType == "tv" || mediaType == "movie" {
		var details *models.Movie
		var fetchErr error
		if mediaType == "tv" {
			details, fetchErr = s.tmdbClient.GetTVDetails(tmdbID)
		} else {
			details, fetchErr = s.tmdbClient.GetMovieDetails(tmdbID)
		}
		if fetchErr != nil {
			return fmt.Errorf("fetch details: %w", fetchErr)
		}
		// Upsert into DB (ON CONFLICT DO UPDATE will fix wrong media_type)
		movie, err := s.repo.Create(ctx, details)
		if err != nil {
			return fmt.Errorf("save movie: %w", err)
		}
		return s.repo.AddToWatchlist(ctx, userID, movie.ID)
	}

	// Fallback: try cache first, then TMDB
	movie, err := s.repo.GetByTMDBID(ctx, tmdbID)
	if err != nil {
		details, fetchErr := s.tmdbClient.GetMovieDetails(tmdbID)
		if fetchErr != nil {
			details, fetchErr = s.tmdbClient.GetTVDetails(tmdbID)
		}
		if fetchErr != nil {
			return fmt.Errorf("movie not found: %w", fetchErr)
		}
		movie, err = s.repo.Create(ctx, details)
		if err != nil {
			return fmt.Errorf("save movie: %w", err)
		}
	}

	return s.repo.AddToWatchlist(ctx, userID, movie.ID)
}

func (s *movieService) RemoveFromWatchlist(ctx context.Context, userID int, movieID int) error {
	return s.repo.RemoveFromWatchlist(ctx, userID, movieID)
}

func (s *movieService) GetWatchlist(ctx context.Context, userID int) ([]models.Movie, error) {
	return s.repo.GetWatchlist(ctx, userID)
}

func (s *movieService) IsInWatchlist(ctx context.Context, userID int, movieID int) (bool, error) {
	return s.repo.IsInWatchlist(ctx, userID, movieID)
}

func (s *movieService) GetPopularMovies(ctx context.Context, page int) ([]models.Movie, error) {
	movies, err := s.tmdbClient.GetPopularMovies(page)
	if err != nil {
		return nil, fmt.Errorf("get popular movies: %w", err)
	}
	return movies, nil
}

func (s *movieService) GetPopularTV(ctx context.Context, page int) ([]models.Movie, error) {
	tvShows, err := s.tmdbClient.GetPopularTV(page)
	if err != nil {
		return nil, fmt.Errorf("get popular tv: %w", err)
	}
	return tvShows, nil
}

func (s *movieService) GetTrendingMovies(ctx context.Context, page int) ([]models.Movie, error) {
	movies, err := s.tmdbClient.GetTrendingMovies(page)
	if err != nil {
		return nil, fmt.Errorf("get trending movies: %w", err)
	}
	return movies, nil
}

func (s *movieService) GetTrendingTV(ctx context.Context, page int) ([]models.Movie, error) {
	tvShows, err := s.tmdbClient.GetTrendingTV(page)
	if err != nil {
		return nil, fmt.Errorf("get trending tv: %w", err)
	}
	return tvShows, nil
}

func (s *movieService) GetUpcomingMovies(ctx context.Context, page int) ([]models.Movie, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	to := from.AddDate(0, 6, 0)

	movies, err := s.tmdbClient.GetUpcomingMovies(from, to)
	if err != nil {
		return nil, fmt.Errorf("get upcoming movies: %w", err)
	}
	return movies, nil
}

func (s *movieService) GetUpcomingTV(ctx context.Context, page int) ([]models.Movie, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	to := from.AddDate(0, 6, 0)

	tvShows, err := s.tmdbClient.GetUpcomingTV(from, to)
	if err != nil {
		return nil, fmt.Errorf("get upcoming tv: %w", err)
	}
	return tvShows, nil
}

func (s *movieService) GetMoviesByFilters(ctx context.Context, filters MovieFilters) ([]models.Movie, error) {
	tmdbFilters := tmdb.MovieFilters{
		StudioIDs:    filters.StudioIDs,
		StreamingIDs: filters.StreamingIDs,
		SortBy:       filters.SortBy,
		Page:         filters.Page,
	}

	movies, err := s.tmdbClient.GetMoviesByFilters(tmdbFilters)
	if err != nil {
		return nil, fmt.Errorf("get movies by filters: %w", err)
	}
	return movies, nil
}

func (s *movieService) GetTVByFilters(ctx context.Context, filters TVFilters) ([]models.Movie, error) {
	tmdbFilters := tmdb.TVFilters{
		StudioIDs:    filters.StudioIDs,
		StreamingIDs: filters.StreamingIDs,
		SortBy:       filters.SortBy,
		Page:         filters.Page,
	}

	tvShows, err := s.tmdbClient.GetTVByFilters(tmdbFilters)
	if err != nil {
		return nil, fmt.Errorf("get tv by filters: %w", err)
	}
	return tvShows, nil
}

func (s *movieService) GetStudios(ctx context.Context) ([]models.ProductionCompany, error) {
	return s.tmdbClient.GetStudios()
}

func (s *movieService) GetStreamingServices(ctx context.Context) ([]tmdb.StreamingService, error) {
	return s.tmdbClient.GetStreamingServices()
}
