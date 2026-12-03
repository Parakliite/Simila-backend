package data

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/parakliite/simila/internal/database"
)

type ReactionImpactModel struct {
	DB *sql.DB
	q  *database.Queries
}

func (m ReactionImpactModel) GetGroupedReactionsForImpact(
	ctx context.Context,
	ratingUserID uuid.UUID,
	cursorCreatedAt time.Time,
	cursorRatingUserID, cursorMediaID uuid.UUID,
	cursorReaction database.ReactionType,
	limit int32,
) ([]ReactionAggregated, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := m.q.GetGroupedReactionsForImpact(ctx, database.GetGroupedReactionsForImpactParams{
		RatingUserID:       ratingUserID,
		CursorCreatedAt:    cursorCreatedAt,
		CursorRatingUserID: cursorRatingUserID,
		CursorMediaID:      cursorMediaID,
		CursorReaction:     cursorReaction,
		RowLimit:           limit,
	})
	if err != nil {
		return nil, fmt.Errorf("get grouped reactions for impact: %w", err)
	}

	type reactionGroupKey struct {
		ratingUserID uuid.UUID
		mediaID      uuid.UUID
		reaction     database.ReactionType
	}

	groups := make([]ReactionAggregated, 0, len(rows))
	groupIndexes := make(map[reactionGroupKey]int)
	for _, row := range rows {
		key := reactionGroupKey{row.RatingUserID, row.MediaID, row.Reaction}
		index, ok := groupIndexes[key]
		if !ok {
			groupType := SingleReaction
			if row.ReactionCount > 1 {
				groupType = GroupedReaction
			}
			groups = append(groups, ReactionAggregated{
				Type:      groupType,
				ID:        row.ID,
				Reaction:  row.Reaction,
				CreatedAt: row.CreatedAt,
				UpdatedAt: row.UpdatedAt,
				Reactors:  make([]ReactionUser, 0, row.ReactionCount),
				RatingUser: ReactionUser{
					ID:                row.RatingUserID,
					Name:              row.RatingUserName,
					ProfilePictureURL: row.RatingUserProfilePictureUrl,
				},
				Media: ReactionMedia{
					ID:            row.MediaID,
					TmdbID:        row.TmdbID,
					Title:         row.Title,
					OriginalTitle: row.OriginalTitle,
					PosterPath:    row.PosterPath,
					BackdropPath:  row.BackdropPath,
					MediaType:     row.MediaType,
				},
				Rating: ReactionRating{
					RatingValue: translateRatingValueOutbound(row.RatingValue),
					WatchedDate: nullTimeToPtr(row.WatchedDate),
					CreatedAt:   row.RatingCreatedAt,
					UpdatedAt:   row.RatingUpdatedAt,
				},
				Count: int(row.ReactionCount),
			})
			index = len(groups) - 1
			groupIndexes[key] = index
		}

		groups[index].Reactors = append(groups[index].Reactors, ReactionUser{
			ID:                row.ReactorUserID,
			Name:              row.ReactorName,
			ProfilePictureURL: row.ReactorProfilePictureUrl,
		})
	}

	return groups, nil
}
