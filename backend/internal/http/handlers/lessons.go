package handlers

import (
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/http/response"
	"github.com/sbalak/alongside/backend/internal/lessons"
	"github.com/sbalak/alongside/backend/internal/topics"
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
	NewerAvailable     bool            `json:"newerAvailable"`
	Content            lessons.Content `json:"content"`
	Drawing            *drawingPayload `json:"drawing,omitempty"`
}

type drawingPayload struct {
	MediaType  string `json:"mediaType"`
	DataBase64 string `json:"dataBase64"`
}

func lessonData(r lessons.Result) lessonPayload {
	payload := lessonPayload{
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
		NewerAvailable:     r.NewerAvailable,
		Content:            r.Lesson.Content,
	}
	if len(r.DrawingPNG) > 0 {
		payload.Drawing = &drawingPayload{
			MediaType:  "image/png",
			DataBase64: base64.StdEncoding.EncodeToString(r.DrawingPNG),
		}
	}
	return payload
}

func GetLesson(svc *lessons.Service, topicSvc *topics.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		topicID := r.PathValue("topicId")
		locale := r.URL.Query().Get("locale")
		childID := r.URL.Query().Get("childId")
		preferCurrent := r.URL.Query().Get("current") == "1"
		var pin string
		if topicSvc != nil && childID != "" && !preferCurrent {
			parent, ok := middleware.ParentFromContext(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sign in to continue.")
				return
			}
			var err error
			pin, err = topicSvc.PinnedLesson(r.Context(), parent.ID, childID, topicID)
			if err != nil {
				writeFamilyError(w, err)
				return
			}
		}
		res, err := svc.GetOrGenerate(r.Context(), topicID, locale, lessons.OpenOptions{
			PinnedLessonID: pin,
			PreferCurrent:  preferCurrent,
		})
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
