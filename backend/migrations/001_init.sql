-- Cloud PostgreSQL schema for Yatrio backend

CREATE TABLE IF NOT EXISTS cities (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    state TEXT NOT NULL,
    is_available BOOLEAN NOT NULL DEFAULT FALSE,
    subtitle TEXT
);

CREATE TABLE IF NOT EXISTS bus_stops (
    id TEXT PRIMARY KEY,
    city_id TEXT NOT NULL REFERENCES cities(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    area TEXT NOT NULL,
    map_x DOUBLE PRECISION NOT NULL,
    map_y DOUBLE PRECISION NOT NULL,
    lat DOUBLE PRECISION,
    lng DOUBLE PRECISION,
    distance_from_user_km DOUBLE PRECISION NOT NULL DEFAULT 0,
    is_landmark BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_bus_stops_city_id ON bus_stops(city_id);

CREATE TABLE IF NOT EXISTS bus_routes (
    id TEXT PRIMARY KEY,
    city_id TEXT NOT NULL REFERENCES cities(id) ON DELETE CASCADE,
    bus_number TEXT NOT NULL,
    duration_minutes INTEGER NOT NULL,
    boarding_stop_id TEXT NOT NULL,
    boarding_stop_name TEXT NOT NULL,
    destination_stop_id TEXT NOT NULL,
    destination_stop_name TEXT NOT NULL,
    stop_count INTEGER NOT NULL,
    walking_distance_km DOUBLE PRECISION NOT NULL,
    key_stop_names JSONB NOT NULL DEFAULT '[]'::jsonb,
    all_stop_names JSONB NOT NULL DEFAULT '[]'::jsonb,
    polyline_points JSONB NOT NULL DEFAULT '[]'::jsonb,
    sample_departures JSONB NOT NULL DEFAULT '[]'::jsonb,
    frequency_text TEXT NOT NULL,
    operating_hours TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_bus_routes_city_id ON bus_routes(city_id);
CREATE INDEX IF NOT EXISTS idx_bus_routes_destination ON bus_routes(destination_stop_id);

CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    auth_provider TEXT NOT NULL DEFAULT 'firebase',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_preferences (
    user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    onboarding_completed BOOLEAN NOT NULL DEFAULT FALSE,
    selected_city_id TEXT NOT NULL DEFAULT 'delhi',
    language_code TEXT NOT NULL DEFAULT 'en',
    notifications_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    voice_assistant_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    battery_saver_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_favourite_stops (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    stop_id TEXT NOT NULL REFERENCES bus_stops(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, stop_id)
);

CREATE TABLE IF NOT EXISTS user_favourite_routes (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    route_id TEXT NOT NULL REFERENCES bus_routes(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, route_id)
);

CREATE TABLE IF NOT EXISTS journeys (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    route_id TEXT NOT NULL REFERENCES bus_routes(id) ON DELETE RESTRICT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    status TEXT NOT NULL CHECK (status IN ('active', 'completed'))
);

CREATE INDEX IF NOT EXISTS idx_journeys_user_id ON journeys(user_id, started_at DESC);
