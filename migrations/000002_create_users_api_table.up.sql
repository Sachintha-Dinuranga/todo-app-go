CREATE TABLE IF NOT EXISTS users (
    id  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP(),
    updated_At TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP()
);

-- Create an index for the email column in user table
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);