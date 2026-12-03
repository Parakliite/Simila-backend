package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/parakliite/simila/internal/database"
	"github.com/parakliite/simila/internal/validator"
)

type ReactionComment struct {
	ID         uuid.UUID `json:"id"`
	ReactionID uuid.UUID `json:"reaction_id"`
	UserID     uuid.UUID `json:"user_id"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ReactionCommentModel struct {
	DB *sql.DB
	q  *database.Queries
}

func (m ReactionCommentModel) CreateReactionComment(
	ctx context.Context, reactionID, userID uuid.UUID, body string,
) (ReactionComment, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := m.q.CreateReactionComment(ctx, database.CreateReactionCommentParams{
		ReactionID: reactionID,
		UserID:     userID,
		Body:       body,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ReactionComment{}, ErrRecordNotFound
		}
		return ReactionComment{}, fmt.Errorf("create reaction comment: %w", err)
	}
	return fromReactionCommentRow(row), nil
}

func (m ReactionCommentModel) UpdateReactionComment(
	ctx context.Context, id, userID uuid.UUID, body string,
) (ReactionComment, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row, err := m.q.UpdateReactionComment(ctx, database.UpdateReactionCommentParams{
		ID: id, UserID: userID, Body: body,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ReactionComment{}, ErrRecordNotFound
		}
		return ReactionComment{}, fmt.Errorf("update reaction comment: %w", err)
	}
	return fromReactionCommentRow(row), nil
}

func (m ReactionCommentModel) DeleteReactionComment(ctx context.Context, id, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := m.q.DeleteReactionComment(ctx, database.DeleteReactionCommentParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete reaction comment: %w", err)
	}
	if rows == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func (m ReactionCommentModel) ListReactionComments(
	ctx context.Context, reactionID uuid.UUID, cursorCreatedAt time.Time, cursorID uuid.UUID, limit int32,
) ([]ReactionComment, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := m.q.ListReactionComments(ctx, database.ListReactionCommentsParams{
		ReactionID: reactionID, CursorCreatedAt: cursorCreatedAt, CursorID: cursorID, RowLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list reaction comments: %w", err)
	}
	comments := make([]ReactionComment, 0, len(rows))
	for _, row := range rows {
		comments = append(comments, fromReactionCommentRow(row))
	}
	return comments, nil
}

func fromReactionCommentRow(row database.ReactionComment) ReactionComment {
	return ReactionComment{
		ID: row.ID, ReactionID: row.ReactionID, UserID: row.UserID,
		Body: row.Body, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func ValidateReactionCommentBody(v *validator.Validator, body string) {
	trimmed := strings.TrimSpace(body)
	v.Check(trimmed != "", "body", "must not be empty")
	v.Check(utf8.RuneCountInString(trimmed) <= 1500, "body", "must not exceed 1500 characters")
}
