-- Create the database if it doesn't exist
-- CREATE DATABASE notification;

-- Connect to the database
\c notification;

-- templates
CREATE TABLE templates (
  id serial PRIMARY KEY,
  name VARCHAR UNIQUE NOT NULL,
  text TEXT NOT NULL,
  params TEXT[] NOT NULL
);

-- deliveries
CREATE TABLE deliveries (
  uuid UUID PRIMARY KEY,
  template_id INT REFERENCES templates(id),
  user_cas_id BIGINT NOT NULL,
  external_id VARCHAR NOT NULL,
  params_values JSONB NOT NULL
);
