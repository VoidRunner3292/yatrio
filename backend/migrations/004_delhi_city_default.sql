-- Migrate default active city to Delhi for GTFS development phase

INSERT INTO cities (id, name, state, is_available, subtitle)
VALUES ('delhi', 'Delhi', 'Delhi NCR', TRUE, 'Offline GTFS (DTC & DIMTS)')
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    state = EXCLUDED.state,
    is_available = TRUE,
    subtitle = EXCLUDED.subtitle;

ALTER TABLE user_preferences
    ALTER COLUMN selected_city_id SET DEFAULT 'delhi';

UPDATE user_preferences
SET selected_city_id = 'delhi'
WHERE selected_city_id = 'bhopal';
