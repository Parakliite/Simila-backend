package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/parakliite/simila/internal/data"
	"github.com/parakliite/simila/internal/validator"
)

func (app *application) createReactionCommentHandler(w http.ResponseWriter, req *http.Request) {
	user := app.contextGetUser(req)
	reactionID, err := uuid.Parse(req.PathValue("reaction_id"))
	if err != nil {
		app.badRequestResponse(w, req, fmt.Errorf("invalid reaction_id"))
		return
	}

	var input struct {
		Body string `json:"body"`
	}
	if err := app.readJSON(w, req, &input); err != nil {
		app.badRequestResponse(w, req, err)
		return
	}
	v := validator.New()
	data.ValidateReactionCommentBody(v, input.Body)
	if !v.Valid() {
		app.failedValidationResponse(w, req, v.Errors)
		return
	}

	comment, err := app.models.ReactionComments.CreateReactionComment(req.Context(), reactionID, user.ID, input.Body)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, req)
		} else {
			app.serverErrorResponse(w, req, err)
		}
		return
	}
	if err := app.writeJSON(w, http.StatusCreated, envelope{"comment": comment}, nil); err != nil {
		app.serverErrorResponse(w, req, err)
	}
}

func (app *application) updateReactionCommentHandler(w http.ResponseWriter, req *http.Request) {
	user := app.contextGetUser(req)
	commentID, err := uuid.Parse(req.PathValue("comment_id"))
	if err != nil {
		app.badRequestResponse(w, req, fmt.Errorf("invalid comment_id"))
		return
	}

	var input struct {
		Body string `json:"body"`
	}
	if err := app.readJSON(w, req, &input); err != nil {
		app.badRequestResponse(w, req, err)
		return
	}
	v := validator.New()
	data.ValidateReactionCommentBody(v, input.Body)
	if !v.Valid() {
		app.failedValidationResponse(w, req, v.Errors)
		return
	}

	comment, err := app.models.ReactionComments.UpdateReactionComment(req.Context(), commentID, user.ID, input.Body)
	if err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, req)
		} else {
			app.serverErrorResponse(w, req, err)
		}
		return
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"comment": comment}, nil); err != nil {
		app.serverErrorResponse(w, req, err)
	}
}

func (app *application) deleteReactionCommentHandler(w http.ResponseWriter, req *http.Request) {
	user := app.contextGetUser(req)
	commentID, err := uuid.Parse(req.PathValue("comment_id"))
	if err != nil {
		app.badRequestResponse(w, req, fmt.Errorf("invalid comment_id"))
		return
	}
	if err := app.models.ReactionComments.DeleteReactionComment(req.Context(), commentID, user.ID); err != nil {
		if errors.Is(err, data.ErrRecordNotFound) {
			app.notFoundResponse(w, req)
		} else {
			app.serverErrorResponse(w, req, err)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (app *application) listReactionCommentsHandler(w http.ResponseWriter, req *http.Request) {
	reactionID, err := uuid.Parse(req.PathValue("reaction_id"))
	if err != nil {
		app.badRequestResponse(w, req, fmt.Errorf("invalid reaction_id"))
		return
	}

	qs := req.URL.Query()
	limit := app.readInt(qs, "limit", 20)
	if limit < 1 || limit > 50 {
		limit = 20
	}
	cursorID := maxCursorUUID
	cursorCreatedAt := time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
	if cursor := app.readString(qs, "cursor", ""); cursor != "" {
		cursorID, cursorCreatedAt, err = app.decodeCursor(cursor)
		if err != nil {
			app.badRequestResponse(w, req, err)
			return
		}
	}

	comments, err := app.models.ReactionComments.ListReactionComments(req.Context(), reactionID, cursorCreatedAt, cursorID, int32(limit+1))
	if err != nil {
		app.serverErrorResponse(w, req, err)
		return
	}
	var nextCursor *string
	if len(comments) > int(limit) {
		comments = comments[:limit]
		last := comments[len(comments)-1]
		cursor := app.encodeCursor(last.ID, last.CreatedAt)
		nextCursor = &cursor
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"comments": comments, "next_cursor": nextCursor}, nil); err != nil {
		app.serverErrorResponse(w, req, err)
	}
}
