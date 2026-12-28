-- +goose Up
ALTER TABLE article_sections ADD COLUMN discord_compatible_contents TEXT NULL AFTER section_contents;

-- +goose Down
ALTER TABLE article_sections DROP COLUMN discord_compatible_contents;