package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/sbalak/alongside/backend/internal/http/response"
	"github.com/sbalak/alongside/backend/internal/lessons"
)

type lessonPayload struct {
	ID                 string          `json:"id"`
	TopicID            string          `json:"topicId"`
	AgeBand            string          `json:"ageBand"`
	Locale             string          `json:"locale"`
	PromptVersion      string          `json:"promptVersion"`
	GeneratedAt        string          `json:"generatedAt"`
	GenerationProvider string          `json:"generationProvider"`
	GenerationModel    string          `json:"generationModel,omitempty"`
	FromCache          bool            `json:"fromCache"`
	Stale              bool            `json:"stale"`
	Notice             string          `json:"notice,omitempty"`
	Content            lessons.Content `json:"content"`
}

func lessonData(r lessons.Result) lessonPayload {
	return lessonPayload{
		ID:                 r.Lesson.ID,
		TopicID:            r.Lesson.TopicID,
		AgeBand:            r.Lesson.AgeBand,
		Locale:             r.Lesson.Locale,
		PromptVersion:      r.Lesson.PromptVersion,
		GeneratedAt:        r.Lesson.GeneratedAt.UTC().Format(time.RFC3339),
		GenerationProvider: r.Lesson.GenerationProvider,
		GenerationModel:    r.Lesson.GenerationModel,
		FromCache:          r.FromCache,
		Stale:              r.Stale,
		Notice:             r.Notice,
		Content:            r.Lesson.Content,
	}
}

func GetLesson(svc *lessons.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		topicID := r.PathValue("topicId")
		locale := r.URL.Query().Get("locale")
		res, err := svc.GetOrGenerate(r.Context(), topicID, locale)
		if err != nil {
			if errors.Is(err, lessons.ErrNotFound) {
				response.Error(w, http.StatusNotFound, "NOT_FOUND", "We could not find that topic.")
				return
			}
			response.Error(w, http.StatusInternalServerError, "INTERNAL", "We could not prepare this lesson right now. Please try again.")
			return
		}
		response.JSON(w, http.StatusOK, lessonData(res))
	}
}

func RefreshLesson(svc *lessons.Service, devOnly bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !devOnly {
			response.Error(w, http.StatusNotFound, "NOT_FOUND", "Not found.")
			return
		}
		topicID := r.PathValue("topicId")
		locale := r.URL.Query().Get("locale")
		res, err := svc.Refresh(r.Context(), topicID, locale)
		if err != nil {
			if errors.Is(err, lessons.ErrNotFound) {
				response.Error(w, http.StatusNotFound, "NOT_FOUND", "We could not find that topic.")
				return
			}
			response.Error(w, http.StatusInternalServerError, "INTERNAL", "We could not refresh this lesson right now.")
			return
		}
		response.JSON(w, http.StatusOK, lessonData(res))
	}
}
