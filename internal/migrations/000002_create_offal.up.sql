CREATE TABLE IF NOT EXISTS offal (
    id int primary key,
    name VARCHAR(55),
    multiple BOOL NOT NULL DEFAULT false
)