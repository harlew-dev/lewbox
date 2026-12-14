-- +goose Up
-- How long sandboxd waits for the guest agent in a new Firecracker VM to
-- answer, SB_FIRECRACKER_HANDSHAKE_TIMEOUT. NULL means not written, so
-- AerolVM's own 5s default applies. Firecracker clusters only.
ALTER TABLE clusters ADD COLUMN firecracker_handshake_timeout TEXT;

-- +goose Down
ALTER TABLE clusters DROP COLUMN firecracker_handshake_timeout;
