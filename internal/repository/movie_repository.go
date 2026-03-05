package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/another/streamwait/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MovieRepository interface {
	GetByTMDBID(ctx context.Context, tmdbID int) (*models.Movie, error)
	Create(ctx context.Context, movie *models.Movie) (*models.Movie, error)
	AddToWatchlist(ctx context.Context, userID, movieID int) error
	RemoveFromWatchlist(ctx context.Context, userID, movieID int) error
	GetWatchlist(ctx context.Context, userID int) ([]models.Movie, error)
	IsInWatchlist(ctx context.Context, userID, movieID int) (bool, error)
}

type movieRepository struct {
	pool *pgxpool.Pool
}

func NewMovieRepository(pool *pgxpool.Pool) MovieRepository {
	return &movieRepository{pool: pool}
}

func (r *movieRepository) GetByTMDBID(ctx context.Context, tmdbID int) (*models.Movie, error) {
	query := `SELECT id, tmdb_id, title, overview, poster_path, release_date, vote_average, media_type, created_at
		FROM movies WHERE tmdb_id = $1`

	var m models.Movie
	err := r.pool.QueryRow(ctx, query, tmdbID).Scan(
		&m.ID, &m.TMDBID, &m.Title, &m.Overview, &m.PosterPath,
		&m.ReleaseDate, &m.VoteAverage, &m.MediaType, &m.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *movieRepository) Create(ctx context.Context, movie *models.Movie) (*models.Movie, error) {
	query := `INSERT INTO movies (tmdb_id, title, overview, poster_path, release_date, vote_average, media_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tmdb_id) DO UPDATE SET
			title = EXCLUDED.title,
			overview = EXCLUDED.overview,
			poster_path = EXCLUDED.poster_path,
			release_date = EXCLUDED.release_date,
			vote_average = EXCLUDED.vote_average,
			media_type = EXCLUDED.media_type
		RETURNING id, tmdb_id, title, overview, poster_path, release_date, vote_average, media_type, created_at`

	var m models.Movie
	err := r.pool.QueryRow(ctx, query,
		movie.TMDBID, movie.Title, movie.Overview, movie.PosterPath,
		movie.ReleaseDate, movie.VoteAverage, movie.MediaType, time.Now(),
	).Scan(
		&m.ID, &m.TMDBID, &m.Title, &m.Overview, &m.PosterPath,
		&m.ReleaseDate, &m.VoteAverage, &m.MediaType, &m.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create movie: %w", err)
	}
	return &m, nil
}

func (r *movieRepository) AddToWatchlist(ctx context.Context, userID, movieID int) error {
	query := `INSERT INTO watchlist (user_id, movie_id, status, created_at)
		VALUES ($1, $2, 'waiting', $3)
		ON CONFLICT (user_id, movie_id) DO NOTHING`

	_, err := r.pool.Exec(ctx, query, userID, movieID, time.Now())
	if err != nil {
		return fmt.Errorf("add to watchlist: %w", err)
	}
	return nil
}

func (r *movieRepository) RemoveFromWatchlist(ctx context.Context, userID, movieID int) error {
	query := `DELETE FROM watchlist WHERE user_id = $1 AND movie_id = $2`
	_, err := r.pool.Exec(ctx, query, userID, movieID)
	if err != nil {
		return fmt.Errorf("remove from watchlist: %w", err)
	}
	return nil
}

func (r *movieRepository) GetWatchlist(ctx context.Context, userID int) ([]models.Movie, error) {
	query := `SELECT m.id, m.tmdb_id, m.title, m.overview, m.poster_path, m.release_date, m.vote_average, m.media_type, m.created_at
		FROM movies m
		INNER JOIN watchlist w ON m.id = w.movie_id
		WHERE w.user_id = $1
		ORDER BY w.created_at DESC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get watchlist: %w", err)
	}
	defer rows.Close()

	var movies []models.Movie
	for rows.Next() {
		var m models.Movie
		if err := rows.Scan(
			&m.ID, &m.TMDBID, &m.Title, &m.Overview, &m.PosterPath,
			&m.ReleaseDate, &m.VoteAverage, &m.MediaType, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan watchlist movie: %w", err)
		}
		movies = append(movies, m)
	}
	return movies, nil
}

func (r *movieRepository) IsInWatchlist(ctx context.Context, userID, movieID int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM watchlist WHERE user_id = $1 AND movie_id = $2)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, userID, movieID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check watchlist: %w", err)
	}
	return exists, nil
}
