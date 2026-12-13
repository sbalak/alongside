package handlers

import (
	"net/http"

	"github.com/sbalak/alongside/backend/internal/family"
	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/http/response"
)

type childBody struct {
	Name        *string `json:"name"`
	DateOfBirth *string `json:"dateOfBirth"`
	Gender      *string `json:"gender"`
	IsActive    *bool   `json:"isActive"`
}

// ListChildren returns the active children in the signed-in family.
func ListChildren(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		children, err := accounts.ListChildren(r.Context(), parent.ID)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"children": childList(children)})
	}
}

// CreateChild adds a child to the signed-in family.
func CreateChild(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body childBody
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		child, err := accounts.CreateChild(r.Context(), parent.ID, childInput(body))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusCreated, map[string]any{"child": childData(child)})
	}
}

// GetChild returns one child in the signed-in family.
func GetChild(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		child, err := accounts.GetChild(r.Context(), parent.ID, r.PathValue("childId"))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"child": childData(child)})
	}
}

// PatchChild edits one child in the signed-in family.
func PatchChild(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body childBody
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		child, err := accounts.UpdateChild(r.Context(), parent.ID, r.PathValue("childId"), childInput(body))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"child": childData(child)})
	}
}

// ListInterests returns interests for a child in the signed-in family.
func ListInterests(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		interests, err := accounts.ListInterests(r.Context(), parent.ID, r.PathValue("childId"))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"interests": interestList(interests)})
	}
}

// CreateInterest adds an interest for a child in the signed-in family.
func CreateInterest(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body struct {
			Name string `json:"name"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		interest, err := accounts.AddInterest(r.Context(), parent.ID, r.PathValue("childId"), body.Name)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusCreated, map[string]any{"interest": interestData(interest)})
	}
}

// PatchInterest edits an interest for a child in the signed-in family.
func PatchInterest(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body struct {
			Name     *string `json:"name"`
			IsActive *bool   `json:"isActive"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		interest, err := accounts.UpdateInterest(r.Context(), parent.ID, r.PathValue("childId"), r.PathValue("interestId"), body.Name, body.IsActive)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"interest": interestData(interest)})
	}
}

// DeleteInterest deactivates an interest. The row stays so it can be restored.
func DeleteInterest(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		if err := accounts.DeactivateInterest(r.Context(), parent.ID, r.PathValue("childId"), r.PathValue("interestId")); err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"active": false})
	}
}

func childInput(body childBody) family.ChildInput {
	input := family.ChildInput{}
	if body.Name != nil {
		input.Name = *body.Name
	}
	if body.DateOfBirth != nil {
		input.DateOfBirth = *body.DateOfBirth
	}
	if body.Gender != nil {
		input.Gender = *body.Gender
		input.GenderSet = true
	}
	if body.IsActive != nil {
		input.IsActive = *body.IsActive
		input.IsActiveSet = true
	}
	return input
}

func childList(children []family.Child) []any {
	out := make([]any, 0, len(children))
	for _, child := range children {
		out = append(out, childData(child))
	}
	return out
}

func childData(child family.Child) map[string]any {
	var gender any
	if child.Gender != "" {
		gender = child.Gender
	}
	var window any
	if child.AgeWindow != "" {
		window = child.AgeWindow
	}
	return map[string]any{
		"id":          child.ID,
		"name":        child.Name,
		"dateOfBirth": child.DateOfBirth,
		"gender":      gender,
		"ageYears":    child.AgeYears,
		"ageWindow":   window,
		"isActive":    child.IsActive,
	}
}

func interestList(interests []family.Interest) []any {
	out := make([]any, 0, len(interests))
	for _, interest := range interests {
		out = append(out, interestData(interest))
	}
	return out
}

func interestData(interest family.Interest) map[string]any {
	return map[string]any{
		"id":       interest.ID,
		"name":     interest.Name,
		"isActive": interest.IsActive,
	}
}

// GetRhythm returns the 7-slot learning rhythm for a child in the signed-in family.
func GetRhythm(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		slots, err := accounts.ListRhythmSlots(r.Context(), parent.ID, r.PathValue("childId"))
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"slots": rhythmList(slots)})
	}
}

// PutRhythm replaces the 7-slot learning rhythm for a child in the signed-in family.
func PutRhythm(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body struct {
			Slots []struct {
				Position      int     `json:"position"`
				SlotType      string  `json:"slotType"`
				LearningWorld *string `json:"learningWorld"`
				PinnedWeekday *int    `json:"pinnedWeekday"`
			} `json:"slots"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		input := make([]family.RhythmSlot, 0, len(body.Slots))
		for _, item := range body.Slots {
			world := ""
			if item.LearningWorld != nil {
				world = *item.LearningWorld
			}
			input = append(input, family.RhythmSlot{
				Position:      item.Position,
				SlotType:      item.SlotType,
				LearningWorld: world,
				PinnedWeekday: item.PinnedWeekday,
			})
		}
		saved, err := accounts.SaveRhythmSlots(r.Context(), parent.ID, r.PathValue("childId"), input)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"slots": rhythmList(saved)})
	}
}

func rhythmList(slots []family.RhythmSlot) []any {
	out := make([]any, 0, len(slots))
	for _, slot := range slots {
		var world any
		if slot.LearningWorld != "" {
			world = slot.LearningWorld
		}
		var weekday any
		if slot.PinnedWeekday != nil {
			weekday = *slot.PinnedWeekday
		}
		out = append(out, map[string]any{
			"position":      slot.Position,
			"slotType":      slot.SlotType,
			"learningWorld": world,
			"pinnedWeekday": weekday,
		})
	}
	return out
}
