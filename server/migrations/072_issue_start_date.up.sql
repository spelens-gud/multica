ALTER TABLE issue
ADD COLUMN start_date TIMESTAMPTZ;

CREATE INDEX idx_issue_start_date ON issue(workspace_id, start_date);
