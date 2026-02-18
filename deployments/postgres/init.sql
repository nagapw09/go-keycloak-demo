-- This file is executed by the official Postgres docker entrypoint ONLY on first init
-- (i.e., when the data directory is empty).
--
-- NOTE: If the app-db volume was already initialized before this file existed/changed,
-- you must recreate the app-db volume/data directory for this script to run.

-- Ensure role/user "app" exists (idempotent)
DO
$$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'app') THEN
    CREATE ROLE app LOGIN PASSWORD 'app';
  END IF;
END
$$;

-- Ensure database "app" exists and is owned by role "app" (idempotent)
DO
$$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_database WHERE datname = 'app') THEN
    CREATE DATABASE app OWNER app;
  END IF;
END
$$;

-- Create schema objects in the "app" database
\connect app

CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  keycloak_sub TEXT NOT NULL UNIQUE,
  email TEXT NOT NULL DEFAULT '',
  preferred_username TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
