CREATE TABLE teams (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

--bun:split

CREATE INDEX teams_name_idx ON teams (name);
