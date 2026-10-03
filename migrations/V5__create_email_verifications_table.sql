-- Tokens temporários de verificação de e-mail (expiração de 24h, uso único)
CREATE TABLE "project-manager".user_email_verifications (
    token      UUID PRIMARY KEY, -- UUIDv7
    user_id    UUID NOT NULL REFERENCES "project-manager".users(id) ON DELETE CASCADE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_email_verifications_user_id ON "project-manager".user_email_verifications(user_id);
