-- Migration: Add provider fields to downloads table
-- Created: 2025-10-24
-- Description: Adds provider_name and provider_task_id columns to support multiple offline download providers

-- Add provider_name column to store the provider identifier (e.g., 'halalcloud')
ALTER TABLE downloads ADD COLUMN provider_name VARCHAR(50);

-- Add provider_task_id column to store the provider-specific task identifier
ALTER TABLE downloads ADD COLUMN provider_task_id VARCHAR(255);

-- Add index on provider_name for efficient filtering
CREATE INDEX idx_downloads_provider_name ON downloads(provider_name);

-- Add index on provider_task_id for efficient lookups
CREATE INDEX idx_downloads_provider_task_id ON downloads(provider_task_id);

-- Add composite index for provider_name and provider_task_id
CREATE INDEX idx_downloads_provider_name_task_id ON downloads(provider_name, provider_task_id);

-- Update existing records to set a default provider (if needed)
-- Uncomment the following line if you want to set a default for existing records:
-- UPDATE downloads SET provider_name = 'default' WHERE provider_name IS NULL;

-- Optional: Add comment to columns for documentation
COMMENT ON COLUMN downloads.provider_name IS 'The offline download provider name (e.g., halalcloud, aria2, etc.)';
COMMENT ON COLUMN downloads.provider_task_id IS 'The task ID assigned by the provider for tracking download status';
