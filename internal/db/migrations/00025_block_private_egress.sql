-- +goose Up
-- Whether every node of the cluster keeps sandboxes off private networks
-- (RFC 1918, link-local, CGNAT, multicast) with an AerolVM egress deny floor.
-- On by default, including for clusters that existed before: their nodes
-- show as outdated until `lewbox node configure` applies it.
ALTER TABLE clusters ADD COLUMN block_private_egress INTEGER NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE clusters DROP COLUMN block_private_egress;
