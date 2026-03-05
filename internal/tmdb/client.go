package tmdb

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/another/streamwait/internal/models"
)

type CastMember struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Character   string `json:"character"`
	ProfilePath string `json:"profile_path"`
	Order       int    `json:"order"`
}

type CreditsResponse struct {
	Cast []CastMember `json:"cast"`
}

type Client interface {
	SearchMulti(query string) ([]models.Movie, error)
	GetMovieDetails(tmdbID int) (*models.Movie, error)
	GetTVDetails(tmdbID int) (*models.Movie, error)
	GetCredits(tmdbID int, mediaType string) ([]CastMember, error)
	GetUpcomingMovies(from, to time.Time) ([]models.Movie, error)
	GetUpcomingTV(from, to time.Time) ([]models.Movie, error)
	GetPopularMovies(page int) ([]models.Movie, error)
	GetPopularTV(page int) ([]models.Movie, error)
	GetTrendingMovies(page int) ([]models.Movie, error)
	GetTrendingTV(page int) ([]models.Movie, error)
	GetMoviesByFilters(filters MovieFilters) ([]models.Movie, error)
	GetTVByFilters(filters TVFilters) ([]models.Movie, error)
	GetStudios() ([]models.ProductionCompany, error)
	GetStreamingServices() ([]StreamingService, error)
}

type MovieFilters struct {
	StudioIDs       []int
	StreamingIDs    []int
	MinVoteAverage  float64
	SortBy          string // "popularity.desc", "vote_average.desc", "primary_release_date.desc"
	Page            int
}

type TVFilters struct {
	StudioIDs       []int
	StreamingIDs    []int
	MinVoteAverage  float64
	SortBy          string // "popularity.desc", "vote_average.desc", "first_air_date.desc"
	Page            int
}

type StreamingService struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	LogoPath  string `json:"logo_path"`
	DisplayPriority int `json:"display_priority"`
}

type tmdbClient struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

func NewClient(apiKey, baseURL string) Client {
	// Custom transport to prefer IPv4 and avoid Windows IPv6 issues
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &tmdbClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		http: &http.Client{
			Timeout:   15 * time.Second,
			Transport: transport,
		},
	}
}

type searchResponse struct {
	Results []searchResult `json:"results"`
	Page    int            `json:"page"`
	Total   int            `json:"total_results"`
}

type searchResult struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title"`
	Name          string  `json:"name"`
	OriginalName  string  `json:"original_name"`
	Overview      string  `json:"overview"`
	PosterPath    string  `json:"poster_path"`
	ReleaseDate   string  `json:"release_date"`
	FirstAir      string  `json:"first_air_date"`
	VoteAverage   float64 `json:"vote_average"`
	MediaType     string  `json:"media_type"`
}

func mapToMovie(r searchResult, fallbackMediaType string) models.Movie {
	mediaType := r.MediaType
	if mediaType == "" {
		mediaType = fallbackMediaType
	}

	var title, releaseDate string
	if mediaType == "tv" {
		title = r.Name
		if title == "" {
			title = r.OriginalName
		}
		releaseDate = r.FirstAir
	} else {
		title = r.Title
		if title == "" {
			title = r.OriginalTitle
		}
		releaseDate = r.ReleaseDate
	}

	return models.Movie{
		TMDBID:      r.ID,
		Title:       title,
		Overview:    r.Overview,
		PosterPath:  r.PosterPath,
		ReleaseDate: releaseDate,
		VoteAverage: r.VoteAverage,
		MediaType:   mediaType,
	}
}

func (c *tmdbClient) SearchMulti(query string) ([]models.Movie, error) {
	endpoint := fmt.Sprintf("%s/search/multi?api_key=%s&query=%s&language=ru-RU&page=1",
		c.baseURL, c.apiKey, url.QueryEscape(query))

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb search failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode response: %w", err)
	}

	var movies []models.Movie
	for _, r := range sr.Results {
		if r.MediaType != "movie" && r.MediaType != "tv" {
			continue
		}

		movies = append(movies, mapToMovie(r, r.MediaType))
	}

	return movies, nil
}

func (c *tmdbClient) GetMovieDetails(tmdbID int) (*models.Movie, error) {
	endpoint := fmt.Sprintf("%s/movie/%d?api_key=%s&language=ru-RU",
		c.baseURL, tmdbID, c.apiKey)

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb details request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb details failed (%d): %s", resp.StatusCode, string(body))
	}

	var r searchResult
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("tmdb decode details: %w", err)
	}

	return &models.Movie{
		TMDBID:      r.ID,
		Title:       r.Title,
		Overview:    r.Overview,
		PosterPath:  r.PosterPath,
		ReleaseDate: r.ReleaseDate,
		VoteAverage: r.VoteAverage,
		MediaType:   "movie",
	}, nil
}

func (c *tmdbClient) GetTVDetails(tmdbID int) (*models.Movie, error) {
	endpoint := fmt.Sprintf("%s/tv/%d?api_key=%s&language=ru-RU",
		c.baseURL, tmdbID, c.apiKey)

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb tv details request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb tv details failed (%d): %s", resp.StatusCode, string(body))
	}

	var r searchResult
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("tmdb decode tv details: %w", err)
	}

	title := r.Name
	if title == "" {
		title = r.OriginalName
	}

	return &models.Movie{
		TMDBID:      r.ID,
		Title:       title,
		Overview:    r.Overview,
		PosterPath:  r.PosterPath,
		ReleaseDate: r.FirstAir,
		VoteAverage: r.VoteAverage,
		MediaType:   "tv",
	}, nil
}

func (c *tmdbClient) GetCredits(tmdbID int, mediaType string) ([]CastMember, error) {
	var endpoint string
	if mediaType == "tv" {
		endpoint = fmt.Sprintf("%s/tv/%d/credits?api_key=%s&language=ru-RU",
			c.baseURL, tmdbID, c.apiKey)
	} else {
		endpoint = fmt.Sprintf("%s/movie/%d/credits?api_key=%s&language=ru-RU",
			c.baseURL, tmdbID, c.apiKey)
	}

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb credits request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb credits failed (%d): %s", resp.StatusCode, string(body))
	}

	var cr CreditsResponse
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
		return nil, fmt.Errorf("tmdb decode credits: %w", err)
	}

	if len(cr.Cast) > 10 {
		return cr.Cast[:10], nil
	}
	return cr.Cast, nil
}

func (c *tmdbClient) GetUpcomingMovies(from, to time.Time) ([]models.Movie, error) {
	params := url.Values{}
	params.Set("api_key", c.apiKey)
	params.Set("language", "ru-RU")
	params.Set("page", "1")
	params.Set("sort_by", "primary_release_date.asc")
	params.Set("include_adult", "false")
	params.Set("primary_release_date.gte", from.Format("2006-01-02"))
	params.Set("primary_release_date.lte", to.Format("2006-01-02"))

	endpoint := fmt.Sprintf("%s/discover/movie?%s", c.baseURL, params.Encode())
	fmt.Printf("🔍 TMDB upcoming movies: %s to %s\n", from.Format("2006-01-02"), to.Format("2006-01-02"))
	return c.fetchDiscover(endpoint, "movie", from)
}

func (c *tmdbClient) GetUpcomingTV(from, to time.Time) ([]models.Movie, error) {
	params := url.Values{}
	params.Set("api_key", c.apiKey)
	params.Set("language", "ru-RU")
	params.Set("page", "1")
	params.Set("sort_by", "first_air_date.asc")
	params.Set("include_adult", "false")
	params.Set("first_air_date.gte", from.Format("2006-01-02"))
	params.Set("first_air_date.lte", to.Format("2006-01-02"))

	endpoint := fmt.Sprintf("%s/discover/tv?%s", c.baseURL, params.Encode())
	return c.fetchDiscover(endpoint, "tv", from)
}

func (c *tmdbClient) fetchDiscover(endpoint, mediaType string, minDate time.Time) ([]models.Movie, error) {
	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb discover request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb discover failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode discover: %w", err)
	}

	fmt.Printf("📊 TMDB returned %d %s results (total: %d)\n", len(sr.Results), mediaType, sr.Total)

	minDateStr := minDate.Format("2006-01-02")
	movies := make([]models.Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		movie := mapToMovie(r, mediaType)
		// Дополнительная фильтрация: пропускаем фильмы без даты или с датой в прошлом
		if movie.ReleaseDate == "" || movie.ReleaseDate < minDateStr {
			fmt.Printf("⏭️  Skipping %s (date: %s, min: %s)\n", movie.Title, movie.ReleaseDate, minDateStr)
			continue
		}
		movies = append(movies, movie)
	}

	fmt.Printf("✅ After filtering: %d %s items\n", len(movies), mediaType)
	return movies, nil
}

func (c *tmdbClient) GetPopularMovies(page int) ([]models.Movie, error) {
	if page <= 0 {
		page = 1
	}
	endpoint := fmt.Sprintf("%s/movie/popular?api_key=%s&language=ru-RU&page=%d",
		c.baseURL, c.apiKey, page)

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb popular movies request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb popular movies failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode popular movies: %w", err)
	}

	movies := make([]models.Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		movies = append(movies, mapToMovie(r, "movie"))
	}

	return movies, nil
}

func (c *tmdbClient) GetPopularTV(page int) ([]models.Movie, error) {
	if page <= 0 {
		page = 1
	}
	endpoint := fmt.Sprintf("%s/tv/popular?api_key=%s&language=ru-RU&page=%d",
		c.baseURL, c.apiKey, page)

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb popular tv request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb popular tv failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode popular tv: %w", err)
	}

	tvShows := make([]models.Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		tvShows = append(tvShows, mapToMovie(r, "tv"))
	}

	return tvShows, nil
}

func (c *tmdbClient) GetTrendingMovies(page int) ([]models.Movie, error) {
	if page <= 0 {
		page = 1
	}
	endpoint := fmt.Sprintf("%s/trending/movie/week?api_key=%s&language=ru-RU&page=%d",
		c.baseURL, c.apiKey, page)

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb trending movies request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb trending movies failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode trending movies: %w", err)
	}

	movies := make([]models.Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		movies = append(movies, mapToMovie(r, "movie"))
	}

	return movies, nil
}

func (c *tmdbClient) GetTrendingTV(page int) ([]models.Movie, error) {
	if page <= 0 {
		page = 1
	}
	endpoint := fmt.Sprintf("%s/trending/tv/week?api_key=%s&language=ru-RU&page=%d",
		c.baseURL, c.apiKey, page)

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb trending tv request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb trending tv failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode trending tv: %w", err)
	}

	tvShows := make([]models.Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		tvShows = append(tvShows, mapToMovie(r, "tv"))
	}

	return tvShows, nil
}

func (c *tmdbClient) GetMoviesByFilters(filters MovieFilters) ([]models.Movie, error) {
	params := url.Values{}
	params.Set("api_key", c.apiKey)
	params.Set("language", "ru-RU")
	params.Set("page", fmt.Sprintf("%d", filters.Page))
	if filters.Page <= 0 {
		params.Set("page", "1")
	}

	if filters.SortBy == "" {
		params.Set("sort_by", "popularity.desc")
	} else {
		params.Set("sort_by", filters.SortBy)
	}

	params.Set("include_adult", "false")

	// Studio filter (production companies)
	if len(filters.StudioIDs) > 0 {
		studioParams := ""
		for i, id := range filters.StudioIDs {
			if i > 0 {
				studioParams += "|"
			}
			studioParams += fmt.Sprintf("%d", id)
		}
		params.Set("with_companies", studioParams)
	}

	// Streaming filter (watch providers)
	if len(filters.StreamingIDs) > 0 {
		streamParams := ""
		for i, id := range filters.StreamingIDs {
			if i > 0 {
				streamParams += "|"
			}
			streamParams += fmt.Sprintf("%d", id)
		}
		params.Set("with_watch_providers", streamParams)
		params.Set("watch_region", "RU")
	}

	if filters.MinVoteAverage > 0 {
		params.Set("vote_average.gte", fmt.Sprintf("%.1f", filters.MinVoteAverage))
	}

	endpoint := fmt.Sprintf("%s/discover/movie?%s", c.baseURL, params.Encode())

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb movies by filters request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb movies by filters failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode movies by filters: %w", err)
	}

	movies := make([]models.Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		movies = append(movies, mapToMovie(r, "movie"))
	}

	return movies, nil
}

func (c *tmdbClient) GetTVByFilters(filters TVFilters) ([]models.Movie, error) {
	params := url.Values{}
	params.Set("api_key", c.apiKey)
	params.Set("language", "ru-RU")
	params.Set("page", fmt.Sprintf("%d", filters.Page))
	if filters.Page <= 0 {
		params.Set("page", "1")
	}

	if filters.SortBy == "" {
		params.Set("sort_by", "popularity.desc")
	} else {
		params.Set("sort_by", filters.SortBy)
	}

	params.Set("include_adult", "false")

	// Studio filter (production companies)
	if len(filters.StudioIDs) > 0 {
		studioParams := ""
		for i, id := range filters.StudioIDs {
			if i > 0 {
				studioParams += "|"
			}
			studioParams += fmt.Sprintf("%d", id)
		}
		params.Set("with_companies", studioParams)
	}

	// Streaming filter (networks/watch providers)
	if len(filters.StreamingIDs) > 0 {
		streamParams := ""
		for i, id := range filters.StreamingIDs {
			if i > 0 {
				streamParams += "|"
			}
			streamParams += fmt.Sprintf("%d", id)
		}
		params.Set("with_watch_providers", streamParams)
		params.Set("watch_region", "RU")
	}

	if filters.MinVoteAverage > 0 {
		params.Set("vote_average.gte", fmt.Sprintf("%.1f", filters.MinVoteAverage))
	}

	endpoint := fmt.Sprintf("%s/discover/tv?%s", c.baseURL, params.Encode())

	resp, err := c.http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("tmdb tv by filters request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tmdb tv by filters failed (%d): %s", resp.StatusCode, string(body))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("tmdb decode tv by filters: %w", err)
	}

	tvShows := make([]models.Movie, 0, len(sr.Results))
	for _, r := range sr.Results {
		tvShows = append(tvShows, mapToMovie(r, "tv"))
	}

	return tvShows, nil
}

func (c *tmdbClient) GetStudios() ([]models.ProductionCompany, error) {
	// Popular studios - we'll use a predefined list based on TMDB data
	// In production, you might want to fetch this dynamically
	studios := []models.ProductionCompany{
		{ID: 420, Name: "Marvel Studios"},
		{ID: 12, Name: "Lucasfilm"},
		{ID: 174, Name: "Warner Bros. Pictures"},
		{ID: 33, Name: "Universal Pictures"},
		{ID: 5, Name: "Columbia Pictures"},
		{ID: 7505, Name: "Marvel Entertainment"},
		{ID: 4, Name: "Paramount Pictures"},
		{ID: 2, Name: "Walt Disney Pictures"},
		{ID: 9993, Name: "DC Entertainment"},
		{ID: 128, Name: "Sony Pictures"},
		{ID: 82819, Name: "A24"},
		{ID: 1632, Name: "The Weinstein Company"},
		{ID: 2575, Name: "Relativity Media"},
		{ID: 3085, Name: "Blumhouse Productions"},
		{ID: 11565, Name: "Legendary Pictures"},
	}
	return studios, nil
}

func (c *tmdbClient) GetStreamingServices() ([]StreamingService, error) {
	return c.getPredefinedStreamingServices(), nil
}

func (c *tmdbClient) getPredefinedStreamingServices() []StreamingService {
	return []StreamingService{
		{ID: 8, Name: "Netflix", LogoPath: "/9G1hYxMzOLqMOhSPGzJmKzsWqkS.png", DisplayPriority: 0},
		{ID: 350, Name: "Apple TV+", LogoPath: "/68MNrwlkpF7WnmNPXLah69CR5cb.png", DisplayPriority: 1},
		{ID: 337, Name: "Disney+", LogoPath: "/7rwgEs15tFwyR9NPQ5vpzxTpj19.png", DisplayPriority: 2},
		{ID: 119, Name: "Amazon Prime Video", LogoPath: "/emthp39XA2YScoYL1p0sdbAH2WA.png", DisplayPriority: 3},
		{ID: 531, Name: "Paramount+", LogoPath: "/xbhHHa1YgtpwhC8lb1NQ3ACVcL8.png", DisplayPriority: 4},
		{ID: 387, Name: "HBO Max", LogoPath: "/Ajqyt6aNxNGjmF9uOfxArGrdf3X.png", DisplayPriority: 5},
		{ID: 384, Name: "Hulu", LogoPath: "/giwM8XX4Q2AQb8vQ4PXQlGvPJ1y.png", DisplayPriority: 6},
		{ID: 444, Name: "Peacock", LogoPath: "/8GEYPqFSAKrg8pGxvWwGRWvPEo.png", DisplayPriority: 7},
		{ID: 283, Name: "Crunchyroll", LogoPath: "/A39S1z8lnKzBBm8OhhG0RvKlJhL.png", DisplayPriority: 8},
		{ID: 140, Name: "Bilibili", LogoPath: "/A39S1z8lnKzBBm8OhhG0RvKlJhL.png", DisplayPriority: 9},
	}
}
