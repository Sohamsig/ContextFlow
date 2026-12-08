DROP INDEX IF EXISTS idx_context_records_search;

ALTER TABLE context_records
DROP COLUMN IF EXISTS search_vector;
