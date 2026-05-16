DROP INDEX IF EXISTS idx_issue_start_date;

ALTER TABLE issue
DROP COLUMN IF EXISTS start_date;
