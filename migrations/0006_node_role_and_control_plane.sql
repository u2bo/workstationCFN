-- +goose Up
-- +goose NO TRANSACTION

ALTER TABLE nodes ADD COLUMN node_role TEXT NOT NULL DEFAULT 'worker';
CREATE INDEX IF NOT EXISTS idx_nodes_node_role ON nodes(node_role);

-- +goose Down
DROP INDEX IF EXISTS idx_nodes_node_role;
