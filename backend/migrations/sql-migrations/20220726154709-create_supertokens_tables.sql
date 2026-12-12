-- +migrate Up
-- The SuperTokens core used to create these tables. profile has a foreign key on
-- them, so fresh databases need them too. Existing tables are left untouched.
-- +migrate StatementBegin
CREATE TABLE IF NOT EXISTS supertokens_all_auth_recipe_users(
    user_id VARCHAR NOT NULL UNIQUE,
    recipe_id VARCHAR,
    time_joined BIGINT
);

CREATE TABLE IF NOT EXISTS supertokens_emailpassword_users(
    user_id VARCHAR,
    email VARCHAR,
    password_hash VARCHAR,
    time_joined BIGINT
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS supertokens_emailpassword_users;
DROP TABLE IF EXISTS supertokens_all_auth_recipe_users;
-- +migrate StatementEnd