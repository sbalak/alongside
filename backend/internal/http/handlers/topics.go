package handlers

import (
	"net/http"

	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/http/response"
	"github.com/sbalak/alongside/backend/internal/topics"
)

// GetToday returns the selected child's daily topic suggestion.
func GetToday(svc *topics.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		suggestion, err := svc.Today(r.Context(), parent.ID, r.PathValue("childId"))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, suggestionData(suggestion))
	}
}

// PostTodayAction records a parent action (explored, skip reason, defer) on a topic.
func PostTodayAction(svc *topics.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body struct {
			TopicID     string `json:"topicId"`
			Action      string `json:"action"`
			ReasonNote  string `json:"reasonNote"`
			LessonID    string `json:"lessonId"`
			ShowAnother bool   `json:"showAnother"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		suggestion, err := svc.RecordAction(r.Context(), parent.ID, r.PathValue("childId"), body.TopicID, body.Action, body.ReasonNote, body.LessonID, body.ShowAnother)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, suggestionData(suggestion))
	}
}

// PostTodayAnother picks a fresh shuffled topic for today.
func PostTodayAnother(svc *topics.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		suggestion, err := svc.Another(r.Context(), parent.ID, r.PathValue("childId"))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, suggestionData(suggestion))
	}
}

// GetTodayCandidates lists unused topics a parent can manually pick for Today.
func GetTodayCandidates(svc *topics.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		q := r.URL.Query()
		list, err := svc.Candidates(r.Context(), parent.ID, r.PathValue("childId"), q.Get("interest"), q.Get("learningWorld"))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		topicsOut := make([]map[string]any, 0, len(list))
		for i := range list {
			t := list[i]
			topicsOut = append(topicsOut, map[string]any{
				"id":            t.ID,
				"slug":          t.Slug,
				"ageWindow":     t.AgeWindow,
				"learningWorld": t.LearningWorld,
				"subject":       t.Subject,
				"title":         t.Title,
				"summary":       t.Summary,
				"whyReal":       t.WhyReal,
				"whatToNotice":  t.WhatToNotice,
			})
		}
		response.JSON(w, http.StatusOK, map[string]any{"topics": topicsOut})
	}
}

// PostTodayChoose sets a specific unused topic as today's suggestion.
func PostTodayChoose(svc *topics.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body struct {
			TopicID string `json:"topicId"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		suggestion, err := svc.Choose(r.Context(), parent.ID, r.PathValue("childId"), body.TopicID)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, suggestionData(suggestion))
	}
}

func suggestionData(s topics.DailySuggestion) map[string]any {
	var topic any
	if s.Topic != nil {
		topic = map[string]any{
			"id":            s.Topic.ID,
			"slug":          s.Topic.Slug,
			"ageWindow":     s.Topic.AgeWindow,
			"learningWorld": s.Topic.LearningWorld,
			"subject":       s.Topic.Subject,
			"title":         s.Topic.Title,
			"summary":       s.Topic.Summary,
			"whyReal":       s.Topic.WhyReal,
			"whatToNotice":  s.Topic.WhatToNotice,
		}
	}
	var window any
	if s.AgeWindow != "" {
		window = s.AgeWindow
	}
	return map[string]any{
		"localDate":     s.LocalDate,
		"ageWindow":     window,
		"topic":         topic,
		"explored":      s.Explored,
		"deferredToday": s.DeferredToday,
		"exhausted":     s.Exhausted,
	}
}
