-- name: GetOIDCIdentityBySubject :one
SELECT oidc_subject, profileid, email, linked_profileid, created_at, updated_at FROM oidc_identity WHERE oidc_subject=$1;

-- name: CreateOIDCIdentity :exec
INSERT INTO oidc_identity(oidc_subject, profileid, email) VALUES ($1, $2, $3);

-- name: UpdateOIDCEmail :exec
UPDATE oidc_identity SET email=$1, updated_at=now() WHERE oidc_subject=$2;

-- name: SetLinkedProfileID :exec
UPDATE oidc_identity SET linked_profileid=$1, updated_at=now() WHERE oidc_subject=$2;

-- name: UnlinkProfile :exec
UPDATE oidc_identity SET linked_profileid=NULL, updated_at=now() WHERE oidc_subject=$1;

-- name: CreateProfileForOIDC :one
INSERT INTO profile(supertokens_userid, organisation, firstname, lastname, isblocked, telephone, role)
VALUES (NULL, $1, $2, $3, false, $4, $5)
RETURNING profileid;

-- name: GetProfileByEmail :one
SELECT a.profileid, a.organisation, a.firstname, a.lastname, a.role, a.telephone, a.isblocked
FROM profile a
JOIN supertokens_emailpassword_users seu ON seu.user_id = a.supertokens_userid
WHERE seu.email=$1;

-- name: GetUnlinkedNewUsers :many
SELECT i.oidc_subject, i.profileid, i.email, p.firstname, p.lastname, p.organisation
FROM oidc_identity i
JOIN profile p ON p.profileid = i.profileid
WHERE i.linked_profileid IS NULL;

-- name: GetOldUsersForMerge :many
SELECT a.profileid, a.organisation, a.firstname, a.lastname, a.telephone, a.role, seu.email
FROM profile a
JOIN supertokens_emailpassword_users seu ON seu.user_id = a.supertokens_userid
WHERE a.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM oidc_identity i WHERE i.linked_profileid = a.profileid);

-- name: GetOIDCIdentitiesForProfile :many
SELECT oidc_subject, profileid, email, linked_profileid, created_at, updated_at
FROM oidc_identity WHERE profileid=$1;

-- name: DeleteOIDCIdentitiesForProfile :exec
DELETE FROM oidc_identity WHERE profileid=$1;

-- name: TouchLastLogin :exec
-- stamps the login time on the profile behind an OIDC subject (called from the
-- OIDC callback). Linked old profiles are not stamped: the inactivity cron
-- skips them and anonymizes them together with their primary profile.
UPDATE profile SET last_login_at=now()
WHERE profileid = (SELECT i.profileid FROM oidc_identity i WHERE i.oidc_subject=$1);
