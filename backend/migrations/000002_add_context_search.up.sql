ALTER TABLE context_records
ADD COLUMN search_vector TSVECTOR
GENERATED ALWAYS AS (
    to_tsvector('simple', COALESCE(content, ''))
) STORED;

CREATE INDEX idx_context_records_search
ON context_records
USING GIN (search_vector);
