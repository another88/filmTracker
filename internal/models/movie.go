package models

import "time"

type ProductionCompany struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Network struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Movie struct {
	ID                int               `json:"id" db:"id"`
	TMDBID            int               `json:"tmdb_id" db:"tmdb_id"`
	Title             string            `json:"title" db:"title"`
	Overview          string            `json:"overview" db:"overview"`
	PosterPath        string            `json:"poster_path" db:"poster_path"`
	ReleaseDate       string            `json:"release_date" db:"release_date"`
	VoteAverage       float64           `json:"vote_average" db:"vote_average"`
	MediaType         string            `json:"media_type" db:"media_type"` // "movie" or "tv"
	ProductionCompanies []ProductionCompany `json:"production_companies,omitempty"`
	Networks          []Network         `json:"networks,omitempty"`
	CreatedAt         time.Time         `json:"created_at" db:"created_at"`
}

type WatchlistItem struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	MovieID   int       `json:"movie_id" db:"movie_id"`
	Status    string    `json:"status" db:"status"` // "waiting", "watching", "watched"
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Movie     *Movie    `json:"movie,omitempty"`
}
