package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"skilllvlup/internal/entity"
	"skilllvlup/internal/usecase/repo"

	"github.com/xuri/excelize/v2"
)

type CourseUseCase struct {
	courseRepo   repo.CourseRepo
	categoryRepo repo.CategoryRepo
}

func NewCourseUseCase(cr repo.CourseRepo, ctr repo.CategoryRepo) *CourseUseCase {
	return &CourseUseCase{
		courseRepo:   cr,
		categoryRepo: ctr,
	}
}

// КАТЕГОРИИ

func (u *CourseUseCase) GetCategories(ctx context.Context) ([]entity.Category, error) {
	return u.categoryRepo.GetAll(ctx)
}

func (u *CourseUseCase) CreateCategory(ctx context.Context, c entity.Category) (int64, error) {
	return u.categoryRepo.Create(ctx, c)
}

// КУРСЫ

func (u *CourseUseCase) CreateCourse(ctx context.Context, c entity.Course) (int64, error) {
	return u.courseRepo.Create(ctx, c)
}

func (u *CourseUseCase) GetCourses(ctx context.Context, categoryID int64, complexity string) ([]entity.Course, error) {
	return u.courseRepo.GetAll(ctx, categoryID, complexity)
}

func (u *CourseUseCase) GetCourseByID(ctx context.Context, id int64) (entity.Course, error) {
	return u.courseRepo.GetByID(ctx, id)
}

func (u *CourseUseCase) UpdateCourse(ctx context.Context, userID int64, courseID int64, categoryID *int64, title, desc, complexity, cover *string) error {
	existing, err := u.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return err
	}

	if existing.AuthorID != userID {
		return errors.New("access denied: only author can update course")
	}

	if categoryID != nil {
		existing.CategoryID = *categoryID
	}
	if title != nil {
		existing.Title = *title
	}
	if desc != nil {
		existing.Description = *desc
	}
	if complexity != nil {
		existing.Complexity = *complexity
	}
	if cover != nil {
		existing.CoverURL = *cover
	}

	return u.courseRepo.Update(ctx, existing)
}

func (u *CourseUseCase) DeleteCourse(ctx context.Context, userID, courseID int64) error {
	existing, err := u.courseRepo.GetByID(ctx, courseID)
	if err != nil {
		return err
	}

	if existing.AuthorID != userID {
		return errors.New("access denied: only author can delete course")
	}

	return u.courseRepo.Delete(ctx, courseID)
}

// СТРУКТУРА

func (u *CourseUseCase) CreateModule(ctx context.Context, userID int64, m entity.Module) (int64, error) {
	course, err := u.courseRepo.GetByID(ctx, m.CourseID)
	if err != nil {
		return 0, err
	}

	if course.AuthorID != userID {
		return 0, errors.New("access denied: only author can add modules")
	}

	return u.courseRepo.CreateModule(ctx, m)
}

func (u *CourseUseCase) UpdateModule(ctx context.Context, userID int64, moduleID int64, title *string, orderIndex *int) error {
	m, err := u.courseRepo.GetModuleByID(ctx, moduleID)
	if err != nil {
		return err
	}

	course, err := u.courseRepo.GetByID(ctx, m.CourseID)
	if err != nil {
		return err
	}
	if course.AuthorID != userID {
		return errors.New("access denied")
	}

	if title != nil {
		m.Title = *title
	}
	if orderIndex != nil {
		m.OrderIndex = *orderIndex
	}

	return u.courseRepo.UpdateModule(ctx, m)
}

func (u *CourseUseCase) DeleteModule(ctx context.Context, userID int64, moduleID int64) error {
	m, err := u.courseRepo.GetModuleByID(ctx, moduleID)
	if err != nil {
		return err
	}

	course, err := u.courseRepo.GetByID(ctx, m.CourseID)
	if err != nil {
		return err
	}
	if course.AuthorID != userID {
		return errors.New("access denied")
	}

	return u.courseRepo.DeleteModule(ctx, moduleID)
}

func (u *CourseUseCase) CreateLesson(ctx context.Context, userID int64, l entity.Lesson) (int64, error) {
	m, err := u.courseRepo.GetModuleByID(ctx, l.ModuleID)
	if err != nil {
		return 0, err
	}

	course, err := u.courseRepo.GetByID(ctx, m.CourseID)
	if err != nil {
		return 0, err
	}
	if course.AuthorID != userID {
		return 0, errors.New("access denied")
	}

	return u.courseRepo.CreateLesson(ctx, l)
}

func (u *CourseUseCase) UpdateLesson(ctx context.Context, userID int64, lessonID int64, title, contentText *string, orderIndex *int) error {
	l, err := u.courseRepo.GetLessonByID(ctx, lessonID)
	if err != nil {
		return err
	}

	m, err := u.courseRepo.GetModuleByID(ctx, l.ModuleID)
	if err != nil {
		return err
	}

	course, err := u.courseRepo.GetByID(ctx, m.CourseID)
	if err != nil {
		return err
	}
	if course.AuthorID != userID {
		return errors.New("access denied")
	}

	if title != nil {
		l.Title = *title
	}
	if contentText != nil {
		l.ContentText = *contentText
	}
	if orderIndex != nil {
		l.OrderIndex = *orderIndex
	}

	return u.courseRepo.UpdateLesson(ctx, l)
}

func (u *CourseUseCase) DeleteLesson(ctx context.Context, userID int64, lessonID int64) error {
	l, err := u.courseRepo.GetLessonByID(ctx, lessonID)
	if err != nil {
		return err
	}

	m, err := u.courseRepo.GetModuleByID(ctx, l.ModuleID)
	if err != nil {
		return err
	}

	course, err := u.courseRepo.GetByID(ctx, m.CourseID)
	if err != nil {
		return err
	}
	if course.AuthorID != userID {
		return errors.New("access denied")
	}

	return u.courseRepo.DeleteLesson(ctx, lessonID)
}

type CourseStructure struct {
	CourseID int64               `json:"course_id"`
	Modules  []ModuleWithLessons `json:"modules"`
}

type ModuleWithLessons struct {
	entity.Module
	Lessons []entity.Lesson `json:"lessons"`
}

func (u *CourseUseCase) GetCourseStructure(ctx context.Context, courseID int64, userID int64) (CourseStructure, error) {
	modules, err := u.courseRepo.GetModulesByCourseID(ctx, courseID)
	if err != nil {
		return CourseStructure{}, err
	}

	completedLessons := make(map[int64]bool)
	if userID > 0 {
		completedLessons, _ = u.courseRepo.GetCompletedLessonIDs(ctx, userID, courseID)
	}

	var structure CourseStructure
	structure.CourseID = courseID
	structure.Modules = make([]ModuleWithLessons, 0, len(modules))

	for _, m := range modules {
		lessons, err := u.courseRepo.GetLessonsByModuleID(ctx, m.ID)
		if err != nil {
			return CourseStructure{}, err
		}

		for i := range lessons {
			if completedLessons[lessons[i].ID] {
				lessons[i].IsCompleted = true
			}
		}

		structure.Modules = append(structure.Modules, ModuleWithLessons{
			Module:  m,
			Lessons: lessons,
		})
	}

	return structure, nil
}

// ОБУЧЕНИЕ

func (u *CourseUseCase) Enroll(ctx context.Context, userID, courseID int64) error {
	return u.courseRepo.Enroll(ctx, userID, courseID)
}

func (u *CourseUseCase) GetMyCourses(ctx context.Context, userID int64) ([]entity.Course, error) {
	return u.courseRepo.GetEnrolledCourses(ctx, userID)
}

func (u *CourseUseCase) GetCreatedCourses(ctx context.Context, authorID int64) ([]entity.Course, error) {
	return u.courseRepo.GetCreatedCourses(ctx, authorID)
}

func (u *CourseUseCase) GetLesson(ctx context.Context, userID, lessonID int64) (entity.Lesson, error) {
	return u.courseRepo.GetLessonByID(ctx, lessonID)
}

func (u *CourseUseCase) CompleteLesson(ctx context.Context, userID, lessonID int64) error {
	return u.courseRepo.CompleteLesson(ctx, userID, lessonID)
}

// ЭКСПОРТ

func (u *CourseUseCase) GenerateUserReportXLSX(ctx context.Context, userID int64, w io.Writer) error {
	data, err := u.courseRepo.GetUserReportData(ctx, userID)
	if err != nil {
		return err
	}

	f := excelize.NewFile()
	defer f.Close()

	sheet := "Report"
	index, _ := f.NewSheet(sheet)
	f.DeleteSheet("Sheet1")

	// Заголовки
	headers := []string{"Название курса", "Дата записи", "Всего уроков", "Пройдено", "Прогресс (%)"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	// Стили для заголовков
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
	})
	f.SetRowStyle(sheet, 1, 1, style)

	// Данные
	for i, item := range data {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), item.CourseTitle)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.EnrolledAt.Format("02.01.2006"))
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), item.TotalLessons)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), item.CompletedOn)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), fmt.Sprintf("%.2f%%", item.Progress))
	}

	f.SetActiveSheet(index)
	return f.Write(w)
}
