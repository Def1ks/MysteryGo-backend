-- 1. ПОЛЬЗОВАТЕЛИ
CREATE TABLE users (
    user_id      BIGSERIAL PRIMARY KEY,
    telegram_id  BIGINT UNIQUE NOT NULL,
    username     VARCHAR(64),
    first_name   VARCHAR(64),
    last_name    VARCHAR(64),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_telegram ON users (telegram_id);


-- 2. ЗАВЕДЕНИЯ
CREATE TABLE places (
    place_id       SERIAL PRIMARY KEY,

    name           VARCHAR(150) NOT NULL,
    category       VARCHAR(20)  NOT NULL,  -- gastro | night | active
    city           VARCHAR(50)  NOT NULL,  -- kazan | ufa

    address        VARCHAR(200) NOT NULL,
    district       VARCHAR(80), -- район
    lat            NUMERIC(9, 6) NOT NULL,
    lng            NUMERIC(9, 6) NOT NULL,

    avg_check      INT NOT NULL CHECK (avg_check >= 0),
    max_group_size INT NOT NULL CHECK (max_group_size > 0),

    phone          VARCHAR(30),
    photo_url      TEXT,
    format         VARCHAR(100),           -- «Ресторан авторской кухни»
    description    TEXT,                   -- атмосфера / короткий текст

    open_time      TIME,
    close_time     TIME,

    rating         REAL NOT NULL DEFAULT 0 CHECK (rating >= 0 AND rating <= 5),
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,

    -- признаки для фильтров (строго из словаря)
    tags           TEXT[] NOT NULL DEFAULT '{}',
    -- мягкие вайбы: romantic, loud, date, afterparty...
    vibes          TEXT[] NOT NULL DEFAULT '{}',

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_places_category ON places (category);
CREATE INDEX idx_places_city     ON places (city);
CREATE INDEX idx_places_active   ON places (is_active) WHERE is_active = TRUE;
CREATE INDEX idx_places_geo      ON places (lat, lng);
CREATE INDEX idx_places_tags     ON places USING GIN (tags);
CREATE INDEX idx_places_vibes    ON places USING GIN (vibes);


-- 3. ИСТОРИЯ КРУТОК
CREATE TABLE history (
    history_id     BIGSERIAL PRIMARY KEY,

    user_id        BIGINT NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    place_id       INT    NOT NULL REFERENCES places (place_id) ON DELETE RESTRICT,

    mood           VARCHAR(20) NOT NULL,   -- gastro | night | active | random
    budget_limit   INT,
    company_size   INT,
    transport      VARCHAR(10),            -- walk | taxi
    max_travel_min INT,

    -- откуда крутил (если передали геолокацию)
    user_lat       NUMERIC(9, 6),
    user_lng       NUMERIC(9, 6),

    -- issued → revealed → visited / rerolled / cancelled
    status         VARCHAR(20) NOT NULL DEFAULT 'issued',

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_history_user    ON history (user_id);
CREATE INDEX idx_history_place   ON history (place_id);
CREATE INDEX idx_history_created ON history (created_at DESC);


-- 4. ОТЗЫВЫ (1 отзыв на 1 крутку)
CREATE TABLE feedback (
    feedback_id    SERIAL PRIMARY KEY,

    history_id     BIGINT UNIQUE NOT NULL REFERENCES history (history_id) ON DELETE CASCADE,

    place_rating   REAL CHECK (place_rating IS NULL OR (place_rating >= 1 AND place_rating <= 5)),
    service_rating REAL CHECK (service_rating IS NULL OR (service_rating >= 1 AND service_rating <= 5)),

    tags           TEXT[] NOT NULL DEFAULT '{}',  -- интерьер, музыка, сервис, блюда, атмосфера
    comment        TEXT,
    went           BOOLEAN,                       -- дошёл ли до места

    skip_reason TEXT,

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- =============================================
-- Словарь тегов для places.tags (договориться и не нарушать)
-- =============================================
-- no_hookah
-- no_loud_music
-- vegan
-- indoor