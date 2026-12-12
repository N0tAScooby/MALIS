-- +migrate Up
-- +migrate StatementBegin
create table if not exists oidc_identity(
    oidc_subject varchar(128) PRIMARY KEY,
    profileid integer NOT NULL REFERENCES profile(profileid) ON DELETE CASCADE,
    email varchar,
    linked_profileid integer NULL REFERENCES profile(profileid) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

CREATE INDEX idx_oidc_identity_profileid ON oidc_identity(profileid);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS oidc_identity;
-- +migrate StatementEnd