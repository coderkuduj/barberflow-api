-- Initial migration demonstrating the BarberFlow migration tooling.
-- Creates a small schema_info table used to record the applied schema version.
CREATE TABLE schema_info (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

INSERT INTO schema_info (key, value) VALUES ('version', '1');
