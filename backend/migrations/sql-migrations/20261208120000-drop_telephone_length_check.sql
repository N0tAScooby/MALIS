-- +migrate Up
ALTER TABLE profile DROP CONSTRAINT IF EXISTS profile_telephone_check;

-- +migrate Down
ALTER TABLE profile ADD CONSTRAINT profile_telephone_check
    CHECK (length(telephone) > 5 OR telephone IS NULL) NOT VALID;
