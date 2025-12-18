-- +goose Up
ALTER TABLE feeds 
ADD last_fetched TIMESTAMP;

-- +goose Down
ALTER TABLE feeds 
DROP COLUMN last_fetched;