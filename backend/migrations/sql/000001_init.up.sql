CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    avatar_url TEXT DEFAULT '',
    preferences TEXT[] DEFAULT '{}',
    secret_question VARCHAR(255) NOT NULL,
    secret_answer VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Создаем тестового пользователя
INSERT INTO users (email, password, name, avatar_url, preferences, secret_question, secret_answer)
VALUES (
    'admin@test.com',
    '$2a$14$7vG7O8pVrO1.uC.y9n.6n.y9n.6n.y9n.6n.y9n.6n.y9n.6n.y9n.6', -- password123
    'Ivan Admin',
    'https://api.dicebear.com/7.x/avataaars/svg?seed=Ivan',
    ARRAY['Golang', 'Architecture'],
    'Кличка первого питомца?',
    '$2a$14$7vG7O8pVrO1.uC.y9n.6n.y9n.6n.y9n.6n.y9n.6n.y9n.6n.y9n.6' -- barsik
) ON CONFLICT (email) DO NOTHING;
