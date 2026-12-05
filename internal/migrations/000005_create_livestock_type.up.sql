CREATE TABLE IF NOT EXISTS livestock_type (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

ALTER TABLE supply ADD CONSTRAINT supply_livestock_type_fkey
    FOREIGN KEY (livestock_type) REFERENCES livestock_type(id);
