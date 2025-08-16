CREATE TABLE
    access_logs (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
        file_id UUID NOT NULL REFERENCES files (file_id) ON DELETE CASCADE,
        action TEXT NOT NULL CHECK (action IN ('view', 'download')),
        ip_address TEXT,
        user_agent TEXT,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now ()
    );