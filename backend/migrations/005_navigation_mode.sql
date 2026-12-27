-- Add navigation mode ('live' | 'demo') to navigation_sessions
ALTER TABLE navigation_sessions
    ADD COLUMN IF NOT EXISTS mode TEXT NOT NULL DEFAULT 'live';
