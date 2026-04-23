-- Категории курсов
CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    description TEXT
);

INSERT INTO categories (name, description) VALUES
('Программирование', 'Разработка ПО, алгоритмы и языки программирования'),
('Дизайн', 'Графический дизайн, UI/UX и проектирование интерфейсов'),
('Маркетинг', 'Продвижение продуктов и цифровая реклама')
ON CONFLICT (name) DO NOTHING;

-- Курсы
CREATE TABLE IF NOT EXISTS courses (
    id SERIAL PRIMARY KEY,
    author_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id INTEGER REFERENCES categories(id) ON DELETE SET NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    complexity VARCHAR(50) DEFAULT 'beginner',
    cover_url TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Тестовые курсы
INSERT INTO courses (id, author_id, category_id, title, description, complexity, cover_url) VALUES
(1, 1, 1, 'Основы Golang', 'Изучаем основы языка Go с нуля.', 'beginner', 'https://images.unsplash.com/photo-1515879218367-8466d910aaa4'),
(2, 1, 1, 'Clean Architecture на Go', 'Продвинутый курс по проектированию систем.', 'advanced', 'https://images.unsplash.com/photo-1508921912186-1d1a45ebb3c1'),
(3, 1, 2, 'UI/UX Дизайн в Figma', 'Создаем современные интерфейсы.', 'intermediate', 'https://cityhost.ua/upload_img/blog5fd0b739cd195_grafichestiy-deign-reklamy-pic-2-1800.jpg'),
(4, 1, 3, 'Digital Маркетинг 2026', 'Тренды и инструменты продвижения.', 'beginner', 'https://images.unsplash.com/photo-1460925895917-afdab827c52f'),
(5, 1, 1, 'Flutter для мобильной разработки', 'Кроссплатформенные приложения легко.', 'intermediate', 'https://images.unsplash.com/photo-1551650975-87deedd944c3')
ON CONFLICT (id) DO NOTHING;

-- Модули
CREATE TABLE IF NOT EXISTS modules (
    id SERIAL PRIMARY KEY,
    course_id INTEGER NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    order_index INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO modules (id, course_id, title, order_index) VALUES
(1, 1, 'Введение в Go', 1),
(2, 1, 'Синтаксис и типы данных', 2),
(3, 1, 'Управляющие конструкции', 3),
(4, 2, 'Основы архитектуры', 1),
(5, 2, 'Domain-Driven Design', 2),
(6, 2, 'Слои чистой архитектуры', 3),
(7, 3, 'Основы Figma', 1),
(8, 3, 'Работа с компонентами', 2),
(9, 3, 'Прототипирование', 3),
(10, 4, 'Введение в маркетинг', 1),
(11, 4, 'SMM и контент-маркетинг', 2),
(12, 4, 'Контекстная реклама', 3),
(13, 5, 'Что такое Flutter?', 1),
(14, 5, 'Виджеты и верстка', 2),
(15, 5, 'Управление состоянием', 3)
ON CONFLICT (id) DO NOTHING;

-- Уроки
CREATE TABLE IF NOT EXISTS lessons (
    id SERIAL PRIMARY KEY,
    module_id INTEGER NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    content_text TEXT NOT NULL DEFAULT '',
    order_index INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO lessons (id, module_id, title, content_text, order_index) VALUES
(1, 1, 'Урок 1: Что такое Go?', '# Добро пожаловать!\n\nGo — это компилируемый язык программирования с открытым исходным кодом.', 1),
(2, 1, 'Урок 2: Установка окружения', 'Чтобы начать работу, скачайте Go с официального сайта: https://go.dev', 2),
(3, 2, 'Урок 3: Переменные и константы', 'В Go переменные объявляются с помощью ключевого слова `var` или `:=`.', 1),
(4, 3, 'Урок 4: Циклы и условия', 'В Go есть только один цикл — `for`. Условия пишутся через `if-else`.', 1),
(5, 4, 'Архитектура ПО', 'Чистая архитектура — это разделение ответственности...', 1),
(6, 5, 'Введение в DDD', 'Предметно-ориентированное проектирование помогает бороться со сложностью...', 1),
(7, 6, 'Entities и Usecases', 'Сущности содержат бизнес-логику, юзкейсы — сценарии...', 1),
(8, 7, 'Интерфейс Figma', 'Фреймы, слои, компоненты...', 1),
(9, 8, 'Master Components', 'Использование компонентов для масштабируемости дизайна...', 1),
(10, 9, 'Интерактивные прототипы', 'Связывание экранов и анимация переходов...', 1),
(11, 10, 'Целевая аудитория', 'Определение ЦА — первый шаг любого маркетолога...', 1),
(12, 11, 'Стратегия контента', 'Как создавать контент, который продает...', 1),
(13, 12, 'Google Ads и Яндекс.Директ', 'Настройка первых рекламных кампаний...', 1),
(14, 13, 'Установка Flutter SDK', 'Скачайте SDK с flutter.dev и настройте PATH...', 1),
(15, 14, 'Stateless vs Stateful', 'Разница между статичными и динамичными виджетами...', 1),
(16, 15, 'Provider и Riverpod', 'Современные подходы к State Management...', 1)
ON CONFLICT (id) DO NOTHING;

SELECT setval('categories_id_seq', (SELECT MAX(id) FROM categories));
SELECT setval('courses_id_seq', (SELECT MAX(id) FROM courses));
SELECT setval('modules_id_seq', (SELECT MAX(id) FROM modules));
SELECT setval('lessons_id_seq', (SELECT MAX(id) FROM lessons));

-- Остальные таблицы
CREATE TABLE IF NOT EXISTS enrollments (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    course_id INTEGER NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    enrolled_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, course_id)
);

CREATE TABLE IF NOT EXISTS lesson_progress (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    lesson_id INTEGER NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    completed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, lesson_id)
);

-- Индексы
CREATE INDEX IF NOT EXISTS idx_courses_author ON courses(author_id);
CREATE INDEX IF NOT EXISTS idx_courses_category ON courses(category_id);
CREATE INDEX IF NOT EXISTS idx_modules_course ON modules(course_id);
CREATE INDEX IF NOT EXISTS idx_lessons_module ON lessons(module_id);
