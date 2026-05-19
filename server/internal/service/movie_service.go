package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cinetrack/backend/internal/domain/movie"
	"github.com/cinetrack/backend/internal/dto"
	"github.com/cinetrack/backend/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	tmdbBaseURL     = "https://api.themoviedb.org/3"
	tmdbImageURL    = "https://image.tmdb.org/t/p/w500"
	tmdbBackdropURL = "https://image.tmdb.org/t/p/original"
)

// MovieService orchestrates metadata lookup and comments.
type MovieService struct {
	comments *repository.CommentRepository
	client   *http.Client
	apiKey   string
}

// NewMovieService creates a MovieService.
func NewMovieService(comments *repository.CommentRepository, apiKey string) *MovieService {
	return &MovieService{
		comments: comments,
		apiKey:   apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchMetadata looks up TMDB data by ID.
func (s *MovieService) FetchMetadata(ctx context.Context, id string) (movie.Metadata, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return movie.Metadata{}, errors.New("id required")
	}
	if s.apiKey == "" {
		return movie.Metadata{}, errors.New("tmdb api key not configured")
	}

	if strings.HasPrefix(strings.ToLower(id), "tmdb:") {
		parts := strings.Split(id, ":")
		if len(parts) == 3 {
			mediaType := strings.ToLower(parts[1])
			tmdbID := parts[2]
			return s.fetchByTMDBID(ctx, tmdbID, mediaType)
		}
	}

	// Fallback to IMDb ID lookup (legacy or direct input)
	return s.fetchByIMDbID(ctx, id)
}

func (s *MovieService) fetchByTMDBID(ctx context.Context, tmdbID, mediaType string) (movie.Metadata, error) {
	endpoint := "movie"
	if mediaType == "tv" || mediaType == "series" {
		endpoint = "tv"
	}

	url := fmt.Sprintf("%s/%s/%s?api_key=%s&append_to_response=external_ids,credits,similar,videos", tmdbBaseURL, endpoint, tmdbID, s.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := s.client.Do(req)
	if err != nil {
		return movie.Metadata{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return movie.Metadata{}, fmt.Errorf("tmdb api error: %s", resp.Status)
	}

	var result struct {
		ID           int     `json:"id"`
		Title        string  `json:"title"`
		Name         string  `json:"name"`
		ReleaseDate  string  `json:"release_date"`
		FirstAirDate string  `json:"first_air_date"`
		PosterPath   string  `json:"poster_path"`
		BackdropPath string  `json:"backdrop_path"`
		Overview     string  `json:"overview"`
		VoteAverage  float64 `json:"vote_average"`
		ExternalIDs  struct {
			IMDbID string `json:"imdb_id"`
		} `json:"external_ids"`
		Credits struct {
			Cast []struct {
				Name        string `json:"name"`
				Character   string `json:"character"`
				ProfilePath string `json:"profile_path"`
			} `json:"cast"`
			Crew []struct {
				Name string `json:"name"`
				Job  string `json:"job"`
			} `json:"crew"`
		} `json:"credits"`
		Similar struct {
			Results []struct {
				ID           int     `json:"id"`
				Title        string  `json:"title"`
				Name         string  `json:"name"`
				ReleaseDate  string  `json:"release_date"`
				FirstAirDate string  `json:"first_air_date"`
				PosterPath   string  `json:"poster_path"`
				VoteAverage  float64 `json:"vote_average"`
			} `json:"results"`
		} `json:"similar"`
		Videos struct {
			Results []struct {
				Key  string `json:"key"`
				Site string `json:"site"`
				Type string `json:"type"`
			} `json:"results"`
		} `json:"videos"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return movie.Metadata{}, err
	}

	var m movie.Metadata
	m.IMDbID = result.ExternalIDs.IMDbID
	if m.IMDbID == "" {
		m.IMDbID = fmt.Sprintf("tmdb:%s:%d", mediaType, result.ID)
	}

	if mediaType == "movie" {
		m.Title = result.Title
		m.Year = result.ReleaseDate
	} else {
		m.Title = result.Name
		m.Year = result.FirstAirDate
	}
	if len(m.Year) >= 4 {
		m.Year = m.Year[:4]
	}
	if result.PosterPath != "" {
		m.Poster = tmdbImageURL + result.PosterPath
	}
	if result.BackdropPath != "" {
		m.Backdrop = tmdbBackdropURL + result.BackdropPath
	}
	m.Plot = result.Overview
	m.IMDBRating = fmt.Sprintf("%.1f", result.VoteAverage)
	m.Type = mediaType

	// Map Crew
	var directors, writers []string
	for _, c := range result.Credits.Crew {
		if c.Job == "Director" {
			directors = append(directors, c.Name)
		}
		if c.Job == "Screenplay" || c.Job == "Writer" {
			writers = append(writers, c.Name)
		}
	}
	m.Director = strings.Join(directors, ", ")
	m.Writer = strings.Join(writers, ", ")

	// Map Trailer
	for _, v := range result.Videos.Results {
		if v.Site == "YouTube" && v.Type == "Trailer" {
			m.Trailer = fmt.Sprintf("https://www.youtube.com/watch?v=%s", v.Key)
			break
		}
	}

	// Map Cast
	for _, c := range result.Credits.Cast {
		if len(m.Cast) >= 10 {
			break
		}
		castMember := movie.Cast{
			Name:      c.Name,
			Character: c.Character,
		}
		if c.ProfilePath != "" {
			castMember.Image = tmdbImageURL + c.ProfilePath
		}
		m.Cast = append(m.Cast, castMember)
	}

	// Map Similar
	for _, s := range result.Similar.Results {
		if len(m.Similar) >= 6 {
			break
		}
		item := movie.SearchItem{
			Type: mediaType,
		}
		if mediaType == "movie" {
			item.Title = s.Title
			item.Year = s.ReleaseDate
		} else {
			item.Title = s.Name
			item.Year = s.FirstAirDate
		}
		if len(item.Year) >= 4 {
			item.Year = item.Year[:4]
		}
		if s.PosterPath != "" {
			item.Poster = tmdbImageURL + s.PosterPath
		}
		item.Rating = fmt.Sprintf("%.1f", s.VoteAverage)
		item.IMDbID = fmt.Sprintf("tmdb:%s:%d", mediaType, s.ID)
		m.Similar = append(m.Similar, item)
	}

	return m, nil
}

func (s *MovieService) fetchByIMDbID(ctx context.Context, imdbID string) (movie.Metadata, error) {
	url := fmt.Sprintf("%s/find/%s?api_key=%s&external_source=imdb_id", tmdbBaseURL, imdbID, s.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := s.client.Do(req)
	if err != nil {
		return movie.Metadata{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return movie.Metadata{}, fmt.Errorf("tmdb api error: %s", resp.Status)
	}

	var findResult struct {
		MovieResults []struct {
			ID          int     `json:"id"`
			Title       string  `json:"title"`
			ReleaseDate string  `json:"release_date"`
			PosterPath  string  `json:"poster_path"`
			Overview    string  `json:"overview"`
			VoteAverage float64 `json:"vote_average"`
		} `json:"movie_results"`
		TVResults []struct {
			ID           int     `json:"id"`
			Name         string  `json:"name"`
			FirstAirDate string  `json:"first_air_date"`
			PosterPath   string  `json:"poster_path"`
			Overview     string  `json:"overview"`
			VoteAverage  float64 `json:"vote_average"`
		} `json:"tv_results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&findResult); err != nil {
		return movie.Metadata{}, err
	}

	var m movie.Metadata
	m.IMDbID = imdbID

	if len(findResult.MovieResults) > 0 {
		r := findResult.MovieResults[0]
		m.Title = r.Title
		m.Year = r.ReleaseDate
		if len(m.Year) >= 4 {
			m.Year = m.Year[:4]
		}
		if r.PosterPath != "" {
			m.Poster = tmdbImageURL + r.PosterPath
		}
		m.Plot = r.Overview
		m.IMDBRating = fmt.Sprintf("%.1f", r.VoteAverage)
		m.Type = "movie"
	} else if len(findResult.TVResults) > 0 {
		r := findResult.TVResults[0]
		m.Title = r.Name
		m.Year = r.FirstAirDate
		if len(m.Year) >= 4 {
			m.Year = m.Year[:4]
		}
		if r.PosterPath != "" {
			m.Poster = tmdbImageURL + r.PosterPath
		}
		m.Plot = r.Overview
		m.IMDBRating = fmt.Sprintf("%.1f", r.VoteAverage)
		m.Type = "series"
	} else {
		return movie.Metadata{}, errors.New("movie/show not found")
	}

	return m, nil
}

// AddComment stores a new comment from the given user.
func (s *MovieService) AddComment(ctx context.Context, imdbID string, authorID primitive.ObjectID, authorName, avatar string, req dto.CommentRequest) error {
	imdbID = strings.TrimSpace(imdbID)
	if imdbID == "" {
		return errors.New("id required")
	}

	comment := &movie.Comment{
		IMDbID:    imdbID,
		UserID:    authorID,
		UserName:  authorName,
		AvatarURL: avatar,
		Rating:    req.Rating,
		Content:   strings.TrimSpace(req.Content),
	}
	return s.comments.Insert(ctx, comment)
}

// ListComments retrieves comments for the movie.
func (s *MovieService) ListComments(ctx context.Context, imdbID string) ([]movie.Comment, error) {
	return s.comments.ListByIMDbID(ctx, imdbID, 100)
}

// Search looks up movies in TMDB matching the query string.
func (s *MovieService) Search(ctx context.Context, query string, page int) ([]movie.SearchItem, error) {
	keyword := strings.TrimSpace(query)
	if keyword == "" {
		return nil, errors.New("arama kelimesi gerekli")
	}
	if s.apiKey == "" {
		return nil, errors.New("tmdb api key not configured")
	}
	if page < 1 {
		page = 1
	}

	encodedQuery := url.QueryEscape(keyword)
	url := fmt.Sprintf("%s/search/multi?api_key=%s&query=%s&page=%d&language=tr-TR", tmdbBaseURL, s.apiKey, encodedQuery, page)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tmdb api error: %s", resp.Status)
	}

	var payload struct {
		Results []struct {
			ID           int     `json:"id"`
			MediaType    string  `json:"media_type"`
			Title        string  `json:"title"`
			Name         string  `json:"name"`
			ReleaseDate  string  `json:"release_date"`
			FirstAirDate string  `json:"first_air_date"`
			PosterPath   string  `json:"poster_path"`
			VoteAverage  float64 `json:"vote_average"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	var items []movie.SearchItem
	for _, r := range payload.Results {
		if r.MediaType != "movie" && r.MediaType != "tv" {
			continue
		}
		item := movie.SearchItem{
			Type: r.MediaType,
		}
		if r.MediaType == "movie" {
			item.Title = r.Title
			item.Year = r.ReleaseDate
		} else {
			item.Title = r.Name
			item.Year = r.FirstAirDate
		}
		if len(item.Year) >= 4 {
			item.Year = item.Year[:4]
		}
		if r.PosterPath != "" {
			item.Poster = tmdbImageURL + r.PosterPath
		}
		item.Rating = fmt.Sprintf("%.1f", r.VoteAverage)
		item.IMDbID = fmt.Sprintf("tmdb:%s:%d", r.MediaType, r.ID)
		items = append(items, item)
	}

	return items, nil
}

// Discover fetches trending movies/shows.
func (s *MovieService) Discover(ctx context.Context) ([]movie.SearchItem, error) {
	if s.apiKey == "" {
		return nil, errors.New("tmdb api key not configured")
	}
	url := fmt.Sprintf("%s/trending/all/week?api_key=%s", tmdbBaseURL, s.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tmdb api error: %s", resp.Status)
	}

	var payload struct {
		Results []struct {
			ID           int     `json:"id"`
			MediaType    string  `json:"media_type"`
			Title        string  `json:"title"`
			Name         string  `json:"name"`
			ReleaseDate  string  `json:"release_date"`
			FirstAirDate string  `json:"first_air_date"`
			PosterPath   string  `json:"poster_path"`
			VoteAverage  float64 `json:"vote_average"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	var items []movie.SearchItem
	for _, r := range payload.Results {
		if r.MediaType != "movie" && r.MediaType != "tv" {
			continue
		}
		item := movie.SearchItem{
			Type: r.MediaType,
		}
		if r.MediaType == "movie" {
			item.Title = r.Title
			item.Year = r.ReleaseDate
		} else {
			item.Title = r.Name
			item.Year = r.FirstAirDate
		}
		if len(item.Year) >= 4 {
			item.Year = item.Year[:4]
		}
		if r.PosterPath != "" {
			item.Poster = tmdbImageURL + r.PosterPath
		}
		item.Rating = fmt.Sprintf("%.1f", r.VoteAverage)
		item.IMDbID = fmt.Sprintf("tmdb:%s:%d", r.MediaType, r.ID)
		items = append(items, item)
	}
	return items, nil
}
