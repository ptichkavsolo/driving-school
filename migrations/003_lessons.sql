-- Схема и таблица lesson-service.
-- student_id, instructor_id и car_id ссылаются на данные других сервисов,
-- поэтому внешних ключей на них нет: их существование проверяется по gRPC.

CREATE SCHEMA IF NOT EXISTS lessons;

CREATE TABLE IF NOT EXISTS lessons.lessons (
    id            SERIAL PRIMARY KEY,
    student_id    INTEGER,          -- NULL, пока ученик не записан
    instructor_id INTEGER     NOT NULL,
    car_id        INTEGER     NOT NULL,
    start_time    TIMESTAMPTZ NOT NULL,
    end_time      TIMESTAMPTZ NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'planned'
                  CHECK (status IN ('planned', 'completed', 'cancelled')),
    cancel_reason TEXT        NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT lessons_end_after_start CHECK (end_time > start_time)
);

-- Индексы ускоряют поиск занятий инструктора и автомобиля при проверке пересечений.
CREATE INDEX IF NOT EXISTS lessons_instructor_idx ON lessons.lessons (instructor_id, start_time);
CREATE INDEX IF NOT EXISTS lessons_car_idx ON lessons.lessons (car_id, start_time);
