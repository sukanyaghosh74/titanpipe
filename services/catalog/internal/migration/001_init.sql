-- 001_init.sql
CREATE TABLE datasets (
    id SERIAL PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    owner TEXT,
    description TEXT
);

CREATE TABLE versions (
    id SERIAL PRIMARY KEY,
    dataset_id INTEGER REFERENCES datasets(id),
    tag TEXT NOT NULL,
    manifest_id INTEGER
);

CREATE TABLE manifests (
    id SERIAL PRIMARY KEY,
    dataset_id INTEGER REFERENCES datasets(id)
);

CREATE TABLE chunks (
    id SERIAL PRIMARY KEY,
    sha256 TEXT UNIQUE NOT NULL,
    size BIGINT,
    location TEXT
);

CREATE TABLE manifest_chunks (
    manifest_id INTEGER REFERENCES manifests(id),
    chunk_id INTEGER REFERENCES chunks(id),
    PRIMARY KEY (manifest_id, chunk_id)
);

CREATE TABLE provenance (
    id SERIAL PRIMARY KEY,
    chunk_id INTEGER REFERENCES chunks(id),
    agent_id TEXT,
    timestamp TIMESTAMP,
    source TEXT
);
