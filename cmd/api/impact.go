package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/parakliite/simila/internal/database"
)

type impactCursor struct {
	CreatedAt    time.Time             `json:"created_at"`
	RatingUserID uuid.UUID             `json:"rating_user_id"`
	MediaID      uuid.UUID             `json:"media_id"`
	Reaction     database.ReactionType `json:"reaction"`
}

func encodeImpactCursor(cursor impactCursor) string {
	payload, _ := json.Marshal(cursor)
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodeImpactCursor(value string) (impactCursor, error) {
	payload, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return impactCursor{}, errors.New("malformed cursor")
	}
	var cursor impactCursor
	if err := json.Unmarshal(payload, &cursor); err != nil || cursor.CreatedAt.IsZero() ||
		cursor.RatingUserID == uuid.Nil || cursor.MediaID == uuid.Nil || !validImpactReaction(cursor.Reaction) {
		return impactCursor{}, errors.New("malformed cursor")
	}
	return cursor, nil
}

func validImpactReaction(reaction database.ReactionType) bool {
	switch reaction {
	case database.ReactionTypeWatchedBecauseOfYou, database.ReactionTypeGreatPick,
		database.ReactionTypeCurious, database.ReactionTypeHotTake:
		return true
	default:
		return false
	}
}

func (app *application) getImpact(w http.ResponseWriter, req *http.Request) {
	user := app.contextGetUser(req)

	ratingUserID, err := uuid.Parse(req.PathValue("user_id"))
	if err != nil {
		app.badRequestResponse(w, req, fmt.Errorf("invalid user_id"))
		return
	}

	if user.ID != ratingUserID {
		app.unauthorizedRequestResponse(w, req)
		return
	}

	qs := req.URL.Query()
	limit := app.readInt(qs, "limit", 20)
	if limit < 1 || limit > 70 {
		limit = 20
	}

	cursorStr := app.readString(qs, "cursor", "")
	cursorCreatedAt := time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
	cursorRatingUserID := uuid.Nil
	cursorMediaID := uuid.Nil
	cursorReaction := database.ReactionTypeHotTake

	if cursorStr != "" {
		cursor, decodeErr := decodeImpactCursor(cursorStr)
		if decodeErr != nil {
			app.badRequestResponse(w, req, decodeErr)
			return
		}
		cursorCreatedAt = cursor.CreatedAt
		cursorRatingUserID = cursor.RatingUserID
		cursorMediaID = cursor.MediaID
		cursorReaction = cursor.Reaction
	}

	groupedReactions, err := app.models.ReactionImpact.GetGroupedReactionsForImpact(
		req.Context(),
		ratingUserID,
		cursorCreatedAt,
		cursorRatingUserID,
		cursorMediaID,
		cursorReaction,
		limit+1,
	)
	if err != nil {
		app.serverErrorResponse(w, req, err)
		return
	}

	var nextCursor *string
	if len(groupedReactions) > int(limit) {
		groupedReactions = groupedReactions[:limit]
		last := groupedReactions[len(groupedReactions)-1]
		cursor := encodeImpactCursor(impactCursor{
			CreatedAt: last.CreatedAt, RatingUserID: last.RatingUser.ID,
			MediaID: last.Media.ID, Reaction: last.Reaction,
		})
		nextCursor = &cursor
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"impact": groupedReactions, "next_cursor": nextCursor}, nil)
	if err != nil {
		app.serverErrorResponse(w, req, err)
	}
}
