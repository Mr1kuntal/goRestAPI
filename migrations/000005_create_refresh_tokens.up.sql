CREATE TABLE IF NOT EXISTS refresh_tokens (
    ID TEXT PRIMARY KEY,
    Account_id INT NOT NULL REFERENCES accounts(ID) ON DELETE CASCADE,
    Token_hash TEXT NOT NULL UNIQUE,
    Expires_at TIMESTAMP NOT NULL,
    Created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    Revoked_at TIMESTAMP,
    Replaced_by TEXT
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_account_id ON refresh_tokens (Account_id) WHERE Revoked_at IS NULL;
