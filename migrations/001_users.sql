-- Схема и таблица user-service.
-- PostgreSQL выполняет файлы из этой папки сам, по алфавиту, при первом запуске
-- контейнера с пустой базой (папка подключена в /docker-entrypoint-initdb.d).

CREATE SCHEMA IF NOT EXISTS users;

CREATE TABLE IF NOT EXISTS users.users (
    id            SERIAL PRIMARY KEY,
    full_name     VARCHAR(200) NOT NULL CHECK (length(trim(full_name)) > 0),
    email         VARCHAR(254) NOT NULL UNIQUE,
    password_hash VARCHAR(100) NOT NULL,
    role          VARCHAR(20)  NOT NULL CHECK (role IN ('student', 'instructor', 'admin')),
    phone         VARCHAR(30)  NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
