package repository

import (
	"context"
	"fmt"
	"skilllvlup/internal/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CourseRepo struct {
	pool *pgxpool.Pool
}

func NewCourseRepo(pool *pgxpool.Pool) *CourseRepo {
	return &CourseRepo{pool: pool}
}

// КУРСЫ

func (r *CourseRepo) Create(ctx context.Context, c entity.Course) (int64, error) {
	query := `INSERT INTO courses (author_id, category_id, title, description, complexity, cover_url)
              VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	var id int64
	err := r.pool.QueryRow(ctx, query, c.AuthorID, c.CategoryID, c.Title, c.Description, c.Complexity, c.CoverURL).Scan(&id)
	return id, err
}

func (r *CourseRepo) GetByID(ctx context.Context, id int64) (entity.Course, error) {
	query := `SELECT c.id, c.author_id, c.category_id, c.title, c.description, c.complexity, c.cover_url,
              (SELECT COUNT(*) FROM enrollments WHERE course_id = c.id) as enrollment_count,
              c.created_at, c.updated_at
              FROM courses c WHERE c.id = $1`
	var c entity.Course
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.AuthorID, &c.CategoryID, &c.Title, &c.Description, &c.Complexity, &c.CoverURL,
		&c.EnrollmentCount, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func (r *CourseRepo) GetAll(ctx context.Context, categoryID int64, complexity string) ([]entity.Course, error) {
	query := `SELECT c.id, c.author_id, c.category_id, c.title, c.description, c.complexity, c.cover_url,
              (SELECT COUNT(*) FROM enrollments WHERE course_id = c.id) as enrollment_count,
              c.created_at, c.updated_at FROM courses c WHERE 1=1`

	args := []interface{}{}
	argID := 1

	if categoryID > 0 {
		query += fmt.Sprintf(" AND c.category_id = $%d", argID)
		args = append(args, categoryID)
		argID++
	}
	if complexity != "" {
		query += fmt.Sprintf(" AND c.complexity = $%d", argID)
		args = append(args, complexity)
		argID++
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	courses := make([]entity.Course, 0)
	for rows.Next() {
		var c entity.Course
		err := rows.Scan(&c.ID, &c.AuthorID, &c.CategoryID, &c.Title, &c.Description, &c.Complexity, &c.CoverURL,
			&c.EnrollmentCount, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}
	return courses, nil
}

func (r *CourseRepo) Update(ctx context.Context, c entity.Course) error {
	query := `UPDATE courses SET category_id = $1, title = $2, description = $3, complexity = $4, cover_url = $5, updated_at = CURRENT_TIMESTAMP WHERE id = $6`
	_, err := r.pool.Exec(ctx, query, c.CategoryID, c.Title, c.Description, c.Complexity, c.CoverURL, c.ID)
	return err
}

func (r *CourseRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM courses WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

// МОДУЛИ

func (r *CourseRepo) CreateModule(ctx context.Context, m entity.Module) (int64, error) {
	query := `INSERT INTO modules (course_id, title, order_index) VALUES ($1, $2, $3) RETURNING id`
	var id int64
	err := r.pool.QueryRow(ctx, query, m.CourseID, m.Title, m.OrderIndex).Scan(&id)
	return id, err
}

func (r *CourseRepo) GetModuleByID(ctx context.Context, id int64) (entity.Module, error) {
	query := `SELECT id, course_id, title, order_index, created_at FROM modules WHERE id = $1`
	var m entity.Module
	err := r.pool.QueryRow(ctx, query, id).Scan(&m.ID, &m.CourseID, &m.Title, &m.OrderIndex, &m.CreatedAt)
	return m, err
}

func (r *CourseRepo) UpdateModule(ctx context.Context, m entity.Module) error {
	query := `UPDATE modules SET title = $1, order_index = $2 WHERE id = $3`
	_, err := r.pool.Exec(ctx, query, m.Title, m.OrderIndex, m.ID)
	return err
}

func (r *CourseRepo) DeleteModule(ctx context.Context, id int64) error {
	query := `DELETE FROM modules WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *CourseRepo) GetModulesByCourseID(ctx context.Context, courseID int64) ([]entity.Module, error) {
	query := `SELECT id, course_id, title, order_index, created_at FROM modules WHERE course_id = $1 ORDER BY order_index ASC`
	rows, err := r.pool.Query(ctx, query, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	modules := make([]entity.Module, 0)
	for rows.Next() {
		var m entity.Module
		err := rows.Scan(&m.ID, &m.CourseID, &m.Title, &m.OrderIndex, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		modules = append(modules, m)
	}
	return modules, nil
}

// УРОКИ

func (r *CourseRepo) CreateLesson(ctx context.Context, l entity.Lesson) (int64, error) {
	query := `INSERT INTO lessons (module_id, title, content_text, order_index) VALUES ($1, $2, $3, $4) RETURNING id`
	var id int64
	err := r.pool.QueryRow(ctx, query, l.ModuleID, l.Title, l.ContentText, l.OrderIndex).Scan(&id)
	return id, err
}

func (r *CourseRepo) GetLessonByID(ctx context.Context, id int64) (entity.Lesson, error) {
	query := `SELECT id, module_id, title, content_text, order_index, created_at FROM lessons WHERE id = $1`
	var l entity.Lesson
	err := r.pool.QueryRow(ctx, query, id).Scan(&l.ID, &l.ModuleID, &l.Title, &l.ContentText, &l.OrderIndex, &l.CreatedAt)
	return l, err
}

func (r *CourseRepo) UpdateLesson(ctx context.Context, l entity.Lesson) error {
	query := `UPDATE lessons SET title = $1, content_text = $2, order_index = $3 WHERE id = $4`
	_, err := r.pool.Exec(ctx, query, l.Title, l.ContentText, l.OrderIndex, l.ID)
	return err
}

func (r *CourseRepo) DeleteLesson(ctx context.Context, id int64) error {
	query := `DELETE FROM lessons WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *CourseRepo) GetLessonsByModuleID(ctx context.Context, moduleID int64) ([]entity.Lesson, error) {
	query := `SELECT id, module_id, title, content_text, order_index, created_at FROM lessons WHERE module_id = $1 ORDER BY order_index ASC`
	rows, err := r.pool.Query(ctx, query, moduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lessons := make([]entity.Lesson, 0)
	for rows.Next() {
		var l entity.Lesson
		err := rows.Scan(&l.ID, &l.ModuleID, &l.Title, &l.ContentText, &l.OrderIndex, &l.CreatedAt)
		if err != nil {
			return nil, err
		}
		lessons = append(lessons, l)
	}
	return lessons, nil
}

// ОБУЧЕНИЕ

func (r *CourseRepo) Enroll(ctx context.Context, userID, courseID int64) error {
	query := `INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := r.pool.Exec(ctx, query, userID, courseID)
	return err
}

func (r *CourseRepo) IsEnrolled(ctx context.Context, userID, courseID int64) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM enrollments WHERE user_id = $1 AND course_id = $2)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, userID, courseID).Scan(&exists)
	return exists, err
}

func (r *CourseRepo) GetEnrolledCourses(ctx context.Context, userID int64) ([]entity.Course, error) {
	query := `SELECT c.id, c.author_id, c.category_id, c.title, c.description, c.complexity, c.cover_url,
              (SELECT COUNT(*) FROM enrollments WHERE course_id = c.id) as enrollment_count,
              c.created_at, c.updated_at,
              (SELECT COUNT(*) FROM lessons l JOIN modules m ON l.module_id = m.id WHERE m.course_id = c.id) as total_lessons,
              (SELECT COUNT(*) FROM lesson_progress lp JOIN lessons l ON lp.lesson_id = l.id JOIN modules m ON l.module_id = m.id WHERE m.course_id = c.id AND lp.user_id = $1) as completed_lessons
              FROM courses c JOIN enrollments e ON c.id = e.course_id WHERE e.user_id = $1`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	courses := make([]entity.Course, 0)
	for rows.Next() {
		var c entity.Course
		var total, completed int
		err := rows.Scan(&c.ID, &c.AuthorID, &c.CategoryID, &c.Title, &c.Description, &c.Complexity, &c.CoverURL,
			&c.EnrollmentCount, &c.CreatedAt, &c.UpdatedAt, &total, &completed)
		if err != nil {
			return nil, err
		}

		perc := 0.0
		if total > 0 {
			perc = (float64(completed) / float64(total)) * 100
		}
		c.Progress = &entity.CourseProgress{
			TotalLessons:     total,
			CompletedLessons: completed,
			Percentage:       perc,
		}

		courses = append(courses, c)
	}
	return courses, nil
}

func (r *CourseRepo) GetCompletedLessonIDs(ctx context.Context, userID, courseID int64) (map[int64]bool, error) {
	query := `
		SELECT lp.lesson_id
		FROM lesson_progress lp
		JOIN lessons l ON lp.lesson_id = l.id
		JOIN modules m ON l.module_id = m.id
		WHERE lp.user_id = $1 AND m.course_id = $2
	`
	rows, err := r.pool.Query(ctx, query, userID, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	completed := make(map[int64]bool)
	for rows.Next() {
		var lessonID int64
		if err := rows.Scan(&lessonID); err != nil {
			return nil, err
		}
		completed[lessonID] = true
	}
	return completed, nil
}

func (r *CourseRepo) GetCreatedCourses(ctx context.Context, authorID int64) ([]entity.Course, error) {
	query := `SELECT c.id, c.author_id, c.category_id, c.title, c.description, c.complexity, c.cover_url,
              (SELECT COUNT(*) FROM enrollments WHERE course_id = c.id) as enrollment_count,
              c.created_at, c.updated_at
              FROM courses c WHERE c.author_id = $1`
	rows, err := r.pool.Query(ctx, query, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	courses := make([]entity.Course, 0)
	for rows.Next() {
		var c entity.Course
		err := rows.Scan(&c.ID, &c.AuthorID, &c.CategoryID, &c.Title, &c.Description, &c.Complexity, &c.CoverURL,
			&c.EnrollmentCount, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}
	return courses, nil
}

func (r *CourseRepo) CompleteLesson(ctx context.Context, userID, lessonID int64) error {
	query := `INSERT INTO lesson_progress (user_id, lesson_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := r.pool.Exec(ctx, query, userID, lessonID)
	return err
}

func (r *CourseRepo) GetUserReportData(ctx context.Context, userID int64) ([]entity.UserReportItem, error) {
	query := `
		SELECT
			c.title,
			e.enrolled_at,
			(SELECT COUNT(*) FROM lessons l JOIN modules m ON l.module_id = m.id WHERE m.course_id = c.id) as total_lessons,
			(SELECT COUNT(*) FROM lesson_progress lp JOIN lessons l ON lp.lesson_id = l.id JOIN modules m ON l.module_id = m.id WHERE m.course_id = c.id AND lp.user_id = $1) as completed_lessons
		FROM courses c
		JOIN enrollments e ON c.id = e.course_id
		WHERE e.user_id = $1
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var report []entity.UserReportItem
	for rows.Next() {
		var item entity.UserReportItem
		err := rows.Scan(&item.CourseTitle, &item.EnrolledAt, &item.TotalLessons, &item.CompletedOn)
		if err != nil {
			return nil, err
		}
		if item.TotalLessons > 0 {
			item.Progress = (float64(item.CompletedOn) / float64(item.TotalLessons)) * 100
		}
		report = append(report, item)
	}
	return report, nil
}
