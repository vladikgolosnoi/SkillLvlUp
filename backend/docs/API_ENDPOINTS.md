# API SkillLvlUp - Полная документация для Frontend

В данном документе описаны все эндпоинты платформы SkillLvlUp. Также есть файл .html если нужно проверить эндпоинты.

## Базовый URL
`http://localhost:8080`

## Авторизация
Для защищенных эндпоинтов необходимо передавать JWT токен в заголовке:
`Authorization: Bearer <ваш_токен>`

---

## 1. Регистрация и Авторизация

### 1.1. Регистрация
**POST** `/register`
**Body:**
```json
{
  "email": "user@example.com",
  "password": "strongpassword",
  "name": "Ivan Ivanov",
  "avatar_url": "https://example.com/avatar.jpg",
  "preferences": ["Golang", "Flutter"],
  "secret_question": "Кличка первого питомца?",
  "secret_answer": "Барсик"
}
```
**Response (201 Created):** `{"id": 1}`

### 1.2. Авторизация (Логин)
**POST** `/login`
**Body:** `{"email": "user@example.com", "password": "strongpassword"}`
**Response (200 OK):** `{"token": "eyJhbGciOiJIUzI1NiIs..."}`

### 1.3. Восстановление пароля
- Узнать секретный вопрос: **GET** `/forgot-password?email=user@example.com`
- Сбросить пароль: **POST** `/reset-password`
  **Body:** `{"email": "user@example.com", "secret_answer": "Барсик", "new_password": "newpass"}`

---

## 2. Пользователи и Профиль

### 2.1. Мой профиль
**GET** `/me` (Требуется токен)
**Response (200 OK):**
```json
{
  "id": 1,
  "email": "user@example.com",
  "name": "Ivan Ivanov",
  "avatar_url": "https://...",
  "preferences": ["Golang"],
  "created_at": "2026-04-17T12:00:00Z"
}
```

### 2.2. Просмотр профиля другого пользователя
**GET** `/users?id=1` (Требуется токен)
*Возвращает данные пользователя без секретной информации.*

### 2.3. Обновление профиля
**PATCH** `/me` (Требуется токен)
**Body (все поля опциональны):** `{"name": "New Name", "avatar_url": "...", "preferences": ["Golang"]}`

---

## 3. Каталог курсов (Публичные)

### 3.1. Список категорий
**GET** `/categories`

### 3.2. Каталог курсов
**GET** `/courses?category_id=1&complexity=beginner`
*Параметры фильтрации опциональны.*
**Response (200 OK):**
```json
[
  {
    "id": 1,
    "author_id": 1,
    "category_id": 1,
    "title": "Основы Golang",
    "description": "...",
    "complexity": "beginner",
    "cover_url": "https://...",
    "enrollment_count": 150
  }
]
```

---

## 4. Обучение и Прогресс Студента (Требуется токен)

### 4.1. Дашборд "Мои курсы" (С прогрессом)
**GET** `/me/courses`
*Возвращает список курсов, на которые записан студент, включая детальную информацию о прогрессе прохождения.*
**Response (200 OK):**
```json
[
  {
    "id": 1,
    "title": "Основы Golang",
    "cover_url": "https://...",
    "progress": {
      "total_lessons": 15,
      "completed_lessons": 5,
      "percentage": 33.33
    }
  }
]
```
👉 *Используйте поле `percentage` для отрисовки ползунка прогресса.*

### 4.2. Получение оглавления курса
**GET** `/courses/structure?id=1`
*Для авторизованных пользователей возвращает флаг `is_completed` для каждого урока. Это позволяет фронтенду рисовать зеленые галочки напротив пройденных уроков.*
**Response (200 OK):**
```json
{
  "course_id": 1,
  "modules": [
    {
      "id": 1,
      "title": "Введение",
      "lessons": [
        {
          "id": 1,
          "title": "Что такое Go?",
          "is_completed": true 
        },
        {
          "id": 2,
          "title": "Установка",
          "is_completed": false
        }
      ]
    }
  ]
}
```

### 4.3. Запись на курс
**POST** `/courses/enroll?id=1`

### 4.4. Просмотр контента урока
**GET** `/lessons?id=1`
*Возвращает поле `content_text` (Markdown).*

### 4.5. Завершить урок
**POST** `/lessons?id=1`
*Отправляется, когда пользователь дочитал урок и нажал "Далее". Обновляет прогресс.*

---

## 5. Панель Автора (Требуется токен)

### 5.1. Курсы, которые я преподаю
**GET** `/me/created-courses`
*Возвращает список курсов, созданных текущим пользователем.*

### 5.2. Управление Курсом
- **POST** `/courses` — Создание (Обязательны: `category_id`, `title`)
- **PATCH** `/courses?id=1` — Редактирование (Partial update)
- **DELETE** `/courses?id=1` — Удаление курса

### 5.3. Управление Модулями
- **POST** `/modules?course_id=1`
- **PATCH** `/modules?id=1`
- **DELETE** `/modules?id=1`

### 5.4. Управление Уроками
- **POST** `/modules/lessons?module_id=1`
- **PATCH** `/lessons?id=1`
- **DELETE** `/lessons?id=1`

---

## 6. Отчеты
**GET** `/me/reports/export?format=xlsx` (Требуется токен)
*Возвращает бинарный файл `.xlsx`.*
