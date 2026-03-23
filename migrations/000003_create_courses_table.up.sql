CREATE TABLE IF NOT EXISTS courses (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    code TEXT UNIQUE NOT NULL
);

CREATE INDEX idx_course_code ON courses(code);