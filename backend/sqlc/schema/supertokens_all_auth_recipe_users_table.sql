CREATE TABLE supertokens_all_auth_recipe_users(
    user_id VARCHAR,
    recipe_id VARCHAR,
    time_joined bigint
);

CREATE TABLE supertokens_emailpassword_users(
    user_id VARCHAR,
    email VARCHAR,
    password_hash VARCHAR,
    time_joined BIGINT
);