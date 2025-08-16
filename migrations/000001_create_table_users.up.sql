-- để có gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE
    users (
        id UUID primary key default gen_random_uuid (),
        email varchar(50) unique not null,
        password_hash varchar(300) not null,
        full_name varchar(100) not null,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT now ()
    );