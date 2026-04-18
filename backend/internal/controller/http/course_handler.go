package http

import (
	"encoding/json"
	"net/http"
	"skilllvlup/internal/entity"
	"skilllvlup/internal/usecase"
	"strconv"
)

type CourseHandler struct {
	useCase *usecase.CourseUseCase
}

func NewCourseHandler(u *usecase.CourseUseCase) *CourseHandler {
	return &CourseHandler{useCase: u}
}

// КАТЕГОРИИ

func (h *CourseHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.useCase.GetCategories(r.Context())
	if err != nil {
		sendError(w, "failed to get categories", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(categories)
}

func (h *CourseHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var c entity.Category
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	id, err := h.useCase.CreateCategory(r.Context(), c)
	if err != nil {
		sendError(w, "failed to create category", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}

// КУРСЫ

func (h *CourseHandler) GetCourses(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.ParseInt(r.URL.Query().Get("category_id"), 10, 64)
	complexity := r.URL.Query().Get("complexity")

	courses, err := h.useCase.GetCourses(r.Context(), categoryID, complexity)
	if err != nil {
		sendError(w, "failed to get courses", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(courses)
}

func (h *CourseHandler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())

	var c entity.Course
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if c.Title == "" || c.CategoryID == 0 {
		sendError(w, "title and category_id are required", http.StatusBadRequest)
		return
	}

	c.AuthorID = userID

	id, err := h.useCase.CreateCourse(r.Context(), c)
	if err != nil {
		sendError(w, "failed to create course: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}

type updateCourseRequest struct {
	CategoryID  *int64  `json:"category_id"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Complexity  *string `json:"complexity"`
	CoverURL    *string `json:"cover_url"`
}

func (h *CourseHandler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	courseID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if courseID == 0 {
		sendError(w, "id is required", http.StatusBadRequest)
		return
	}

	var req updateCourseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.useCase.UpdateCourse(r.Context(), userID, courseID, req.CategoryID, req.Title, req.Description, req.Complexity, req.CoverURL)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CourseHandler) DeleteCourse(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	courseID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if courseID == 0 {
		sendError(w, "id is required", http.StatusBadRequest)
		return
	}

	err := h.useCase.DeleteCourse(r.Context(), userID, courseID)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CourseHandler) CreateModule(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	courseID, _ := strconv.ParseInt(r.URL.Query().Get("course_id"), 10, 64)

	var m entity.Module
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if m.CourseID == 0 {
		m.CourseID = courseID
	}

	if m.CourseID == 0 || m.Title == "" {
		sendError(w, "course_id and title are required", http.StatusBadRequest)
		return
	}

	id, err := h.useCase.CreateModule(r.Context(), userID, m)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}

type updateModuleRequest struct {
	Title      *string `json:"title"`
	OrderIndex *int    `json:"order_index"`
}

func (h *CourseHandler) UpdateModule(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	moduleID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if moduleID == 0 {
		sendError(w, "id is required", http.StatusBadRequest)
		return
	}

	var req updateModuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.useCase.UpdateModule(r.Context(), userID, moduleID, req.Title, req.OrderIndex)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CourseHandler) DeleteModule(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	moduleID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if moduleID == 0 {
		sendError(w, "id is required", http.StatusBadRequest)
		return
	}

	err := h.useCase.DeleteModule(r.Context(), userID, moduleID)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CourseHandler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	moduleID, _ := strconv.ParseInt(r.URL.Query().Get("module_id"), 10, 64)

	var l entity.Lesson
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if l.ModuleID == 0 {
		l.ModuleID = moduleID
	}

	if l.ModuleID == 0 || l.Title == "" {
		sendError(w, "module_id and title are required", http.StatusBadRequest)
		return
	}

	id, err := h.useCase.CreateLesson(r.Context(), userID, l)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}

type updateLessonRequest struct {
	Title       *string `json:"title"`
	ContentText *string `json:"content_text"`
	OrderIndex  *int    `json:"order_index"`
}

func (h *CourseHandler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	lessonID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if lessonID == 0 {
		sendError(w, "id is required", http.StatusBadRequest)
		return
	}

	var req updateLessonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	err := h.useCase.UpdateLesson(r.Context(), userID, lessonID, req.Title, req.ContentText, req.OrderIndex)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CourseHandler) DeleteLesson(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	lessonID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if lessonID == 0 {
		sendError(w, "id is required", http.StatusBadRequest)
		return
	}

	err := h.useCase.DeleteLesson(r.Context(), userID, lessonID)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CourseHandler) GetCourseStructure(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	userID, _ := GetUserIDFromContext(r.Context())

	structure, err := h.useCase.GetCourseStructure(r.Context(), id, userID)
	if err != nil {
		sendError(w, "failed to get structure", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(structure)
}

// ОБУЧЕНИЕ

func (h *CourseHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	courseID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)

	err := h.useCase.Enroll(r.Context(), userID, courseID)
	if err != nil {
		sendError(w, "failed to enroll", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *CourseHandler) GetMyCourses(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	courses, err := h.useCase.GetMyCourses(r.Context(), userID)
	if err != nil {
		sendError(w, "failed to get courses", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(courses)
}

func (h *CourseHandler) GetCreatedCourses(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	courses, err := h.useCase.GetCreatedCourses(r.Context(), userID)
	if err != nil {
		sendError(w, "failed to get created courses", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(courses)
}

func (h *CourseHandler) GetLesson(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	lessonID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)

	lesson, err := h.useCase.GetLesson(r.Context(), userID, lessonID)
	if err != nil {
		sendError(w, "failed to get lesson", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(lesson)
}

func (h *CourseHandler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())
	lessonID, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)

	err := h.useCase.CompleteLesson(r.Context(), userID, lessonID)
	if err != nil {
		sendError(w, "failed to complete lesson", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *CourseHandler) ExportReport(w http.ResponseWriter, r *http.Request) {
	userID, _ := GetUserIDFromContext(r.Context())

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=skilllvlup_report.xlsx")

	err := h.useCase.GenerateUserReportXLSX(r.Context(), userID, w)
	if err != nil {
		sendError(w, "failed to generate report", http.StatusInternalServerError)
		return
	}
}
