-- Create the database if it doesn't exist
-- CREATE DATABASE device_manager;

-- Connect to the database
\c device_manager;

CREATE TABLE IF NOT EXISTS users (
  id SERIAL PRIMARY KEY,
  cas_id BIGINT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS houses (
  id SERIAL PRIMARY KEY,
  name TEXT UNIQUE NOT NULL,
  user_cas_id BIGINT NOT NULL,
  FOREIGN KEY (user_cas_id) REFERENCES users(cas_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS device_types (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  legacy BOOLEAN NOT NULL DEFAULT FALSE,
  telemetry_types TEXT[] NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  serial_number TEXT UNIQUE NOT NULL,
  house_id INTEGER NOT NULL REFERENCES houses(id) ON DELETE CASCADE,
  type_id INTEGER NOT NULL REFERENCES device_types(id) ON DELETE CASCADE,
  active BOOLEAN NOT NULL DEFAULT TRUE
);
