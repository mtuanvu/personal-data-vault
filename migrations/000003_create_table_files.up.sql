CREATE TABLE
    files (
        file_id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        name TEXT NOT NULL,
        path TEXT NOT NULL,
        folder_id UUID REFERENCES folders (folder_id) ON DELETE CASCADE,
        owner_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
        mime_type TEXT,
        size BIGINT CHECK (size >= 0),
        is_encrypted BOOLEAN DEFAULT FALSE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT now ()
    );