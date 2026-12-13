package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/http/response"
	"github.com/sbalak/alongside/backend/internal/journal"
)

type journalEntryPayload struct {
	ID                string `json:"id"`
	ChildID           string `json:"childId"`
	TopicID           string `json:"topicId,omitempty"`
	TopicTitle        string `json:"topicTitle,omitempty"`
	SessionDate       string `json:"sessionDate"`
	Title             string `json:"title"`
	ChildQuestions    string `json:"childQuestions"`
	InterestingMoment string `json:"interestingMoment"`
	Discovery         string `json:"discovery"`
	ActivityNotes     string `json:"activityNotes"`
	WhatSurprisedUs   string `json:"whatSurprisedUs"`
	ParentReflection  string `json:"parentReflection"`
	NextQuestion      string `json:"nextQuestion"`
	CreatedAt         string `json:"createdAt"`
	UpdatedAt         string `json:"updatedAt"`
}

type exploredTopicPayload struct {
	TopicID       string `json:"topicId"`
	Title         string `json:"title"`
	LearningWorld string `json:"learningWorld"`
	Subject       string `json:"subject"`
	AgeWindow     string `json:"ageWindow"`
	Summary       string `json:"summary"`
	LocalDate     string `json:"localDate"`
	ExploredAt    string `json:"exploredAt"`
}

func toJournalPayload(e journal.Entry) journalEntryPayload {
	return journalEntryPayload{
		ID:                e.ID,
		ChildID:           e.ChildID,
		TopicID:           e.TopicID,
		TopicTitle:        e.TopicTitle,
		SessionDate:       e.SessionDate,
		Title:             e.Title,
		ChildQuestions:    e.ChildQuestions,
		InterestingMoment: e.InterestingMoment,
		Discovery:         e.Discovery,
		ActivityNotes:     e.ActivityNotes,
		WhatSurprisedUs:   e.WhatSurprisedUs,
		ParentReflection:  e.ParentReflection,
		NextQuestion:      e.NextQuestion,
		CreatedAt:         e.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:         e.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toExploredPayload(t journal.ExploredTopic) exploredTopicPayload {
	return exploredTopicPayload{
		TopicID:       t.TopicID,
		Title:         t.Title,
		LearningWorld: t.LearningWorld,
		Subject:       t.Subject,
		AgeWindow:     t.AgeWindow,
		Summary:       t.Summary,
		LocalDate:     t.LocalDate,
		ExploredAt:    t.ExploredAt.UTC().Format(time.RFC3339),
	}
}

func parsePage(r *http.Request) (int, int) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	return limit, offset
}

func writeJournalErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, journal.ErrNotFound):
		response.Error(w, http.StatusNotFound, "NOT_FOUND", "We could not find that record.")
	case errors.Is(err, journal.ErrValidation):
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	default:
		response.Error(w, http.StatusInternalServerError, "INTERNAL", "Something went wrong. Please try again.")
	}
}

func GetJourney(svc *journal.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		userID := parent.ID
		childID := r.PathValue("childId")
		limit, offset := parsePage(r)
		j, err := svc.Journey(r.Context(), userID, childID, limit, offset)
		if err != nil {
			writeJournalErr(w, err)
			return
		}
		entries := make([]journalEntryPayload, 0, len(j.Entries))
		for _, e := range j.Entries {
			entries = append(entries, toJournalPayload(e))
		}
		explored := make([]exploredTopicPayload, 0, len(j.ExploredTopics))
		for _, t := range j.ExploredTopics {
			explored = append(explored, toExploredPayload(t))
		}
		response.JSON(w, http.StatusOK, map[string]any{
			"entries":        entries,
			"exploredTopics": explored,
		})
	}
}

func ListJournal(svc *journal.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		userID := parent.ID
		childID := r.PathValue("childId")
		limit, offset := parsePage(r)
		items, err := svc.ListEntries(r.Context(), userID, childID, limit, offset)
		if err != nil {
			writeJournalErr(w, err)
			return
		}
		out := make([]journalEntryPayload, 0, len(items))
		for _, e := range items {
			out = append(out, toJournalPayload(e))
		}
		response.JSON(w, http.StatusOK, map[string]any{"entries": out})
	}
}

func GetJournalEntry(svc *journal.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		userID := parent.ID
		childID := r.PathValue("childId")
		entryID := r.PathValue("entryId")
		entry, err := svc.GetEntry(r.Context(), userID, childID, entryID)
		if err != nil {
			writeJournalErr(w, err)
			return
		}
		response.JSON(w, http.StatusOK, toJournalPayload(entry))
	}
}

func CreateJournalEntry(svc *journal.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		userID := parent.ID
		childID := r.PathValue("childId")
		var body struct {
			TopicID           string `json:"topicId"`
			SessionDate       string `json:"sessionDate"`
			Title             string `json:"title"`
			ChildQuestions    string `json:"childQuestions"`
			InterestingMoment string `json:"interestingMoment"`
			Discovery         string `json:"discovery"`
			ActivityNotes     string `json:"activityNotes"`
			WhatSurprisedUs   string `json:"whatSurprisedUs"`
			ParentReflection  string `json:"parentReflection"`
			NextQuestion      string `json:"nextQuestion"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.")
			return
		}
		entry, err := svc.CreateEntry(r.Context(), userID, childID, journal.CreateInput{
			TopicID:           body.TopicID,
			SessionDate:       body.SessionDate,
			Title:             body.Title,
			ChildQuestions:    body.ChildQuestions,
			InterestingMoment: body.InterestingMoment,
			Discovery:         body.Discovery,
			ActivityNotes:     body.ActivityNotes,
			WhatSurprisedUs:   body.WhatSurprisedUs,
			ParentReflection:  body.ParentReflection,
			NextQuestion:      body.NextQuestion,
		})
		if err != nil {
			writeJournalErr(w, err)
			return
		}
		response.JSON(w, http.StatusCreated, toJournalPayload(entry))
	}
}

func PatchJournalEntry(svc *journal.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		userID := parent.ID
		childID := r.PathValue("childId")
		entryID := r.PathValue("entryId")
		var body struct {
			SessionDate       *string `json:"sessionDate"`
			Title             *string `json:"title"`
			ChildQuestions    *string `json:"childQuestions"`
			InterestingMoment *string `json:"interestingMoment"`
			Discovery         *string `json:"discovery"`
			ActivityNotes     *string `json:"activityNotes"`
			WhatSurprisedUs   *string `json:"whatSurprisedUs"`
			ParentReflection  *string `json:"parentReflection"`
			NextQuestion      *string `json:"nextQuestion"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body.")
			return
		}
		entry, err := svc.UpdateEntry(r.Context(), userID, childID, entryID, journal.UpdateInput{
			SessionDate:       body.SessionDate,
			Title:             body.Title,
			ChildQuestions:    body.ChildQuestions,
			InterestingMoment: body.InterestingMoment,
			Discovery:         body.Discovery,
			ActivityNotes:     body.ActivityNotes,
			WhatSurprisedUs:   body.WhatSurprisedUs,
			ParentReflection:  body.ParentReflection,
			NextQuestion:      body.NextQuestion,
		})
		if err != nil {
			writeJournalErr(w, err)
			return
		}
		response.JSON(w, http.StatusOK, toJournalPayload(entry))
	}
}

func DeleteJournalEntry(svc *journal.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		userID := parent.ID
		childID := r.PathValue("childId")
		entryID := r.PathValue("entryId")
		if err := svc.DeleteEntry(r.Context(), userID, childID, entryID); err != nil {
			writeJournalErr(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
	}
}
