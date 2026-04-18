package entity

import "time"

type UserReportItem struct {
	CourseTitle   string    `json:"course_title"`
	EnrolledAt    time.Time `json:"enrolled_at"`
	TotalLessons  int       `json:"total_lessons"`
	CompletedOn   int       `json:"completed_lessons"`
	Progress      float64   `json:"progress"` // Процент
}
