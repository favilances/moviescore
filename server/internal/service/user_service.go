package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/cinetrack/backend/internal/domain/user"
	"github.com/cinetrack/backend/internal/dto"
	"github.com/cinetrack/backend/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserService handles profile operations.
type UserService struct {
	users    *repository.UserRepository
	comments *repository.CommentRepository
}

// NewUserService constructs a UserService.
func NewUserService(users *repository.UserRepository, comments *repository.CommentRepository) *UserService {
	return &UserService{
		users:    users,
		comments: comments,
	}
}

// GetProfile returns a sanitized user by ID.
func (s *UserService) GetProfile(ctx context.Context, id primitive.ObjectID) (map[string]any, error) {
	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	profile := sanitizeUser(u)

	// Fetch user comments
	comments, err := s.comments.ListByUserID(ctx, id)
	if err == nil {
		profile["comments"] = comments
		var totalRating float64
		var count int
		for _, c := range comments {
			if c.Rating > 0 {
				totalRating += c.Rating
				count++
			}
		}
		if count > 0 {
			profile["average_rating"] = totalRating / float64(count)
		} else {
			profile["average_rating"] = 0
		}
	}

	return profile, nil
}

// UpdateProfile updates profile fields.
func (s *UserService) UpdateProfile(ctx context.Context, id primitive.ObjectID, req dto.UpdateProfileRequest) (map[string]any, error) {
	update := bson.M{
		"display_name": req.DisplayName,
		"bio":          strings.TrimSpace(req.Bio),
	}
	if req.AvatarURL != "" {
		update["avatar_url"] = req.AvatarURL
	}

	if err := s.users.UpdateFields(ctx, id, update); err != nil {
		return nil, err
	}
	return s.GetProfile(ctx, id)
}

// UpsertWatchEntry adds or updates a watch entry.
func (s *UserService) UpsertWatchEntry(ctx context.Context, id primitive.ObjectID, req dto.WatchEntryRequest) (map[string]any, error) {
	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	imdbID := strings.ToUpper(strings.TrimSpace(req.IMDbID))
	found := false
	for idx := range u.Watchlist {
		if strings.EqualFold(u.Watchlist[idx].IMDbID, imdbID) {
			u.Watchlist[idx] = user.WatchEntry{
				IMDbID:    imdbID,
				Title:     req.Title,
				PosterURL: req.PosterURL,
				Year:      req.Year,
				Rating:    req.Rating,
				Note:      req.Note,
				WatchedAt: normalizeTime(req.WatchedAt),
			}
			found = true
			break
		}
	}

	if !found {
		u.Watchlist = append(u.Watchlist, user.WatchEntry{
			IMDbID:    imdbID,
			Title:     req.Title,
			PosterURL: req.PosterURL,
			Year:      req.Year,
			Rating:    req.Rating,
			Note:      req.Note,
			WatchedAt: normalizeTime(req.WatchedAt),
		})
	}

	sort.SliceStable(u.Watchlist, func(i, j int) bool {
		return u.Watchlist[i].WatchedAt.After(u.Watchlist[j].WatchedAt)
	})

	if err := s.users.ReplaceArray(ctx, id, "watchlist", u.Watchlist); err != nil {
		return nil, err
	}
	return sanitizeUser(u), nil
}

// RemoveWatchEntry removes a watch entry by IMDb ID.
func (s *UserService) RemoveWatchEntry(ctx context.Context, id primitive.ObjectID, imdbID string) error {
	imdbID = strings.ToUpper(strings.TrimSpace(imdbID))
	return s.users.PullFromArray(ctx, id, "watchlist", bson.M{"imdb_id": imdbID})
}

// AddPinnedEntry adds a pinned movie.
func (s *UserService) AddPinnedEntry(ctx context.Context, id primitive.ObjectID, req dto.PinnedEntryRequest) (map[string]any, error) {
	imdbID := strings.ToUpper(strings.TrimSpace(req.IMDbID))
	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	exists := false
	for _, entry := range u.Pinned {
		if strings.EqualFold(entry.IMDbID, imdbID) {
			exists = true
			break
		}
	}
	if exists {
		return nil, errors.New("movie already pinned")
	}

	pinned := append(u.Pinned, user.PinnedEntry{
		IMDbID:    imdbID,
		Title:     req.Title,
		PosterURL: req.PosterURL,
	})

	if len(pinned) > 6 {
		pinned = pinned[len(pinned)-6:]
	}

	if err := s.users.ReplaceArray(ctx, id, "pinned", pinned); err != nil {
		return nil, err
	}

	u.Pinned = pinned
	return sanitizeUser(u), nil
}

// RemovePinnedEntry deletes a pinned movie by IMDb ID.
func (s *UserService) RemovePinnedEntry(ctx context.Context, id primitive.ObjectID, imdbID string) error {
	imdbID = strings.ToUpper(strings.TrimSpace(imdbID))
	return s.users.PullFromArray(ctx, id, "pinned", bson.M{"imdb_id": imdbID})
}

// SearchProfiles searches by display name.
func (s *UserService) SearchProfiles(ctx context.Context, keyword string) ([]map[string]any, error) {
	records, err := s.users.SearchByKeyword(ctx, keyword, 20)
	if err != nil {
		return nil, err
	}
	results := make([]map[string]any, 0, len(records))
	for i := range records {
		results = append(results, sanitizeUser(&records[i]))
	}
	return results, nil
}

func normalizeTime(ts time.Time) time.Time {
	if ts.IsZero() {
		return time.Now()
	}
	return ts
}
