-- Create the database if it doesn't exist
-- CREATE DATABASE person;

-- Connect to the database
\c person;

-- Create the persons table
CREATE TABLE persons (
    uuid UUID PRIMARY KEY,
    user_cas_id BIGINT UNIQUE NOT NULL,
    first_name TEXT,
    last_name TEXT,
    middle_name TEXT,
    email TEXT
);

-- Create indexes for common queries
CREATE INDEX IF NOT EXISTS idx_persons_user_cas_id ON persons(user_cas_id);
