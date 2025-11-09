-- Create the database if it doesn't exist
-- CREATE DATABASE telemetry;

-- Connect to the database
\c telemetry;

CREATE TABLE data (
    uuid UUID PRIMARY KEY,
    device_id INT NOT NULL,
    type VARCHAR(64) NOT NULL,
    value DOUBLE PRECISION NOT NULL
);


