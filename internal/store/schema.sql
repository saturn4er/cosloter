CREATE TABLE IF NOT EXISTS events (
  id          INTEGER PRIMARY KEY,
  title       TEXT NOT NULL,
  tz          TEXT NOT NULL,
  date_start  TEXT NOT NULL,
  date_end    TEXT NOT NULL,
  hour_start  INTEGER NOT NULL,
  hour_end    INTEGER NOT NULL,
  host_token  TEXT NOT NULL UNIQUE,
  created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS participants (
  id        INTEGER PRIMARY KEY,
  event_id  INTEGER NOT NULL REFERENCES events(id),
  name      TEXT NOT NULL,
  token     TEXT NOT NULL UNIQUE,
  is_host   INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS availability (
  participant_id INTEGER NOT NULL REFERENCES participants(id),
  slot_utc       INTEGER NOT NULL,
  PRIMARY KEY (participant_id, slot_utc)
);
