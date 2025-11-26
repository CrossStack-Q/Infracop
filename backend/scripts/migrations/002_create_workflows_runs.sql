CREATE TABLE IF NOT EXISTS workflows (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name TEXT NOT NULL,
  owner_id UUID,
  spec JSONB NOT NULL,
  created_at timestamptz DEFAULT now(),
  updated_at timestamptz DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_workflows_owner ON workflows (owner_id);

CREATE TABLE IF NOT EXISTS runs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  workflow_id UUID REFERENCES workflows(id),
  initiator_id UUID,
  status TEXT NOT NULL CHECK (status IN ('pending','running','success','failed','cancelled')),
  input JSONB,
  output JSONB,
  created_at timestamptz DEFAULT now(),
  started_at timestamptz,
  finished_at timestamptz
);

CREATE TABLE IF NOT EXISTS run_logs (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  run_id UUID REFERENCES runs(id),
  ts timestamptz DEFAULT now(),
  level TEXT,
  message TEXT,
  meta JSONB
);

CREATE INDEX IF NOT EXISTS idx_runs_workflow ON runs (workflow_id);
