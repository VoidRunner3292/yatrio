-- Favourite routes, ordered route stops, and active navigation sessions

CREATE TABLE IF NOT EXISTS favourite_routes (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    route_name TEXT NOT NULL,
    origin_name TEXT NOT NULL,
    origin_latitude DOUBLE PRECISION NOT NULL,
    origin_longitude DOUBLE PRECISION NOT NULL,
    destination_name TEXT NOT NULL,
    destination_latitude DOUBLE PRECISION NOT NULL,
    destination_longitude DOUBLE PRECISION NOT NULL,
    route_id TEXT,
    distance_meters DOUBLE PRECISION NOT NULL DEFAULT 0,
    estimated_duration_seconds DOUBLE PRECISION NOT NULL DEFAULT 0,
    preferences JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_favourite_routes_user_id
    ON favourite_routes(user_id, updated_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS idx_favourite_routes_unique_od
    ON favourite_routes(
        user_id,
        ROUND(origin_latitude::numeric, 4),
        ROUND(origin_longitude::numeric, 4),
        ROUND(destination_latitude::numeric, 4),
        ROUND(destination_longitude::numeric, 4)
    );

CREATE TABLE IF NOT EXISTS favourite_route_stops (
    id TEXT PRIMARY KEY,
    favourite_route_id TEXT NOT NULL REFERENCES favourite_routes(id) ON DELETE CASCADE,
    stop_name TEXT NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    stop_order INTEGER NOT NULL,
    osm_id BIGINT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_favourite_route_stops_route_order
    ON favourite_route_stops(favourite_route_id, stop_order ASC);

CREATE TABLE IF NOT EXISTS navigation_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    favourite_route_id TEXT REFERENCES favourite_routes(id) ON DELETE SET NULL,
    origin_name TEXT NOT NULL,
    origin_latitude DOUBLE PRECISION NOT NULL,
    origin_longitude DOUBLE PRECISION NOT NULL,
    destination_name TEXT NOT NULL,
    destination_latitude DOUBLE PRECISION NOT NULL,
    destination_longitude DOUBLE PRECISION NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'paused', 'completed', 'cancelled')),
    current_stop_index INTEGER NOT NULL DEFAULT 0,
    ordered_stops JSONB NOT NULL DEFAULT '[]'::jsonb,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_navigation_sessions_user_id
    ON navigation_sessions(user_id, started_at DESC);
