package repo

import (
	"context"
	"skilllvlup/internal/entity"
)

type UserRepo interface {
	Create(ctx context.Context, user entity.User) (int64, error)
	GetByEmail(ctx context.Context, email string) (entity.User, error)
	GetByID(ctx context.Context, id int64) (entity.User, error)
	Update(ctx context.Context, user entity.User) error
	Delete(ctx context.Context, id int64) error
}

type CourseRepo interface {
	// Курсы
	Create(ctx context.Context, course entity.Course) (int64, error)
	GetByID(ctx context.Context, id int64) (entity.Course, error)
	GetAll(ctx context.Context, categoryID int64, complexity string) ([]entity.Course, error)
	Update(ctx context.Context, course entity.Course) error
	Delete(ctx context.Context, id int64) error

	// Структура
	CreateModule(ctx context.Context, module entity.Module) (int64, error)
	GetModuleByID(ctx context.Context, id int64) (entity.Module, error)
	GetModulesByCourseID(ctx context.Context, courseID int64) ([]entity.Module, error)
	UpdateModule(ctx context.Context, module entity.Module) error
	DeleteModule(ctx context.Context, id int64) error
	
	CreateLesson(ctx context.Context, lesson entity.Lesson) (int64, error)
	GetLessonByID(ctx context.Context, id int64) (entity.Lesson, error)
	GetLessonsByModuleID(ctx context.Context, moduleID int64) ([]entity.Lesson, error)
	UpdateLesson(ctx context.Context, lesson entity.Lesson) error
	DeleteLesson(ctx context.Context, id int64) error

	// Запись и Прогресс
	Enroll(ctx context.Context, userID, courseID int64) error
	GetEnrolledCourses(ctx context.Context, userID int64) ([]entity.Course, error)
	GetCreatedCourses(ctx context.Context, authorID int64) ([]entity.Course, error)
	IsEnrolled(ctx context.Context, userID, courseID int64) (bool, error)
	CompleteLesson(ctx context.Context, userID, lessonID int64) error
	GetCompletedLessonIDs(ctx context.Context, userID, courseID int64) (map[int64]bool, error)
	GetUserReportData(ctx context.Context, userID int64) ([]entity.UserReportItem, error)
}

type CategoryRepo interface {
	GetAll(ctx context.Context) ([]entity.Category, error)
	GetByID(ctx context.Context, id int64) (entity.Category, error)
	Create(ctx context.Context, category entity.Category) (int64, error)
}
