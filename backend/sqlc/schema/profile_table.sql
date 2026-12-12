-- +migrate Up
-- +migrate StatementBegin
create table if not exists profile(
    profileid integer primary key generated always as identity,
    supertokens_userid varchar(64) UNIQUE,
    organisation varchar(100) not null CHECK(length(organisation) > 2),
    firstname varchar(100) not null CHECK(length(firstname) > 0),
    lastname varchar(100) not null CHECK(length(lastname) > 0),
    telephone varchar(20),
    role varchar(64) not null,
    isblocked boolean not null,
    created_at TIMESTAMP WITH TIME ZONE NOT null DEFAULT now(),
    deleted_at TIMESTAMP WITH TIME ZONE NULL,
    last_login_at TIMESTAMP WITH TIME ZONE NOT null DEFAULT now(),
    CONSTRAINT fk_supertokens_userid
      FOREIGN KEY(supertokens_userid) 
	  REFERENCES supertokens_all_auth_recipe_users(user_id)
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS profile;
-- +migrate StatementEnd
