CREATE TABLE
    file_shares (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        file_id UUID NOT NULL REFERENCES files (file_id) ON DELETE CASCADE,
        shared_with UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
        permission TEXT NOT NULL CHECK (permission IN ('view', 'download')),
        created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        UNIQUE (file_id, shared_with)
    );