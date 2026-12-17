ALTER TABLE doses ADD COLUMN source TEXT NOT NULL DEFAULT 'app' CHECK (source IN ('app', 'mcp'));
ALTER TABLE weights ADD COLUMN source TEXT NOT NULL DEFAULT 'app' CHECK (source IN ('app', 'mcp'));
ALTER TABLE side_effects ADD COLUMN source TEXT NOT NULL DEFAULT 'app' CHECK (source IN ('app', 'mcp'));
ALTER TABLE intakes ADD COLUMN source TEXT NOT NULL DEFAULT 'app' CHECK (source IN ('app', 'mcp'));
