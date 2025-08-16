CREATE TABLE
    folders (
        folder_id UUID primary key default gen_random_uuid (),
        name varchar(30) not null,
        owner_id UUID not null references users (id) on delete cascade,
        parent_id UUID references folders (folder_id) on delete set null,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT now ()
    );