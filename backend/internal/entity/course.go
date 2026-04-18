package entity

import "time"

type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type CourseProgress struct {
	TotalLessons     int     `json:"total_lessons"`
	CompletedLessons int     `json:"completed_lessons"`
	Percentage       float64 `json:"percentage"`
}

type Course struct {
	ID              int64           `json:"id"`
	AuthorID        int64           `json:"author_id"`
	CategoryID      int64           `json:"category_id"`
	Title           string          `json:"title"`
	Description     string          `json:"description"`
	Complexity      string          `json:"complexity"` // beginner, intermediate, advanced
	CoverURL        string          `json:"cover_url,omitempty"`
	EnrollmentCount int64           `json:"enrollment_count"`
	Progress        *CourseProgress `json:"progress,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type Module struct {
	ID         int64     `json:"id"`
	CourseID   int64     `json:"course_id"`
	Title      string    `json:"title"`
	OrderIndex int       `json:"order_index"`
	CreatedAt  time.Time `json:"created_at"`
}

type Lesson struct {
	ID          int64     `json:"id"`
	ModuleID    int64     `json:"module_id"`
	Title       string    `json:"title"`
	ContentText string    `json:"content_text"`
	OrderIndex  int       `json:"order_index"`
	IsCompleted bool      `json:"is_completed"`
	CreatedAt   time.Time `json:"created_at"`
}

type Enrollment struct {
	UserID     int64     `json:"user_id"`
	CourseID   int64     `json:"course_id"`
	EnrolledAt time.Time `json:"enrolled_at"`
}
