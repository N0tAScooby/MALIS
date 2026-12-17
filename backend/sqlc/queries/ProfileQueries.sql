-- name: CreateProfile :exec
INSERT INTO profile(supertokens_userid ,organisation,firstname,lastname, isblocked, telephone, role) VALUES ($1,$2,$3,$4,false, $5, $6);

-- name: GetUsers :many
-- is_oidc       — the profile has its own oidc_identity (a new, post-OIDC user).
-- linked_to_old — this OIDC account has been linked to an old (pre-OIDC) profile.
-- The WHERE NOT EXISTS hides old profiles that have already been linked to a
-- new OIDC account: they are now represented by that OIDC account, so they no
-- longer appear in the Benutzer list. Unlinked old profiles still show.
SELECT
  a.profileid, a.organisation, i.email, a.firstname, a.lastname,
  a.telephone, a.isblocked, a.role,
  (i.profileid IS NOT NULL)::boolean AS is_oidc,
  (i.linked_profileid IS NOT NULL)::boolean AS linked_to_old
FROM profile a
LEFT JOIN oidc_identity i ON i.profileid = a.profileid
WHERE a.deleted_at IS NULL AND NOT EXISTS (
  SELECT 1 FROM oidc_identity o2 WHERE o2.linked_profileid = a.profileid
);

-- name: GetAdminMails :many
SELECT i.email FROM profile a
JOIN oidc_identity i ON i.profileid = a.profileid
WHERE (role='admin' OR role='hausel' OR role='klamottenmeister') AND i.email IS NOT NULL;

-- name: GetMedicalAdminMails :many
SELECT i.email FROM profile a
JOIN oidc_identity i ON i.profileid = a.profileid
WHERE (role='admin' OR role='hausel') AND i.email IS NOT NULL;

-- name: GetClothesAdminMails :many
SELECT i.email FROM profile a
JOIN oidc_identity i ON i.profileid = a.profileid
WHERE role='klamottenmeister' AND i.email IS NOT NULL;


-- name: UpdateProfileInfos :exec
UPDATE profile SET firstname=$1, lastname=$2, telephone=$3, organisation=$4 WHERE profileid=$5;

-- name: SetUserBlockedStatus :exec
UPDATE profile SET isblocked=$1 WHERE profileid=$2;

-- name: UpdateUserRole :exec
Update profile SET role=$1 WHERE profileid=$2;

-- name: AnonymizeProfile :exec
-- DSGVO: replaces all personal data of a profile. The organisation is kept so
-- orders, handouts and invoices stay attributable; the role is reset and the
-- profile blocked so it can never be used again.
UPDATE profile SET firstname=sqlc.arg(firstname), lastname=sqlc.arg(lastname), telephone=NULL,
  role='user', isblocked=true, deleted_at=now()
WHERE profileid=sqlc.arg(profileid);

-- name: AnonymizeSupertokensUserForProfile :exec
UPDATE supertokens_emailpassword_users
SET email = 'geloescht-' || user_id || '@invalid', password_hash = ''
WHERE user_id = (SELECT p.supertokens_userid FROM profile p WHERE p.profileid=$1);

-- name: GetSupertokensEmailForProfile :many
SELECT seu.email FROM supertokens_emailpassword_users seu
JOIN profile p ON p.supertokens_userid = seu.user_id
WHERE p.profileid=$1 AND seu.email IS NOT NULL;

-- name: CountActiveUserAdmins :one
-- profiles that can manage users (globals_roles.AdminRoles)
SELECT count(*) FROM profile
WHERE role IN ('admin', 'hausel') AND isblocked=false AND deleted_at IS NULL;

-- name: GetProfileByID :one
SELECT a.profileid, a.organisation, a.firstname, a.lastname, a.role, a.telephone, a.isblocked FROM profile a WHERE a.profileid=$1;
-- name: GetInactiveProfiles :many
-- normal users (globals_roles.USER) not logged in since $1 that are not yet
-- anonymized. Admins and other privileged roles are never auto-anonymized.
-- Old profiles linked to an OIDC identity are excluded: they are anonymized
-- together with the primary profile (AnonymizeUser follows linked_profileid).
SELECT p.profileid FROM profile p
WHERE p.deleted_at IS NULL AND p.last_login_at < $1 AND p.role = 'user'
  AND NOT EXISTS (SELECT 1 FROM oidc_identity i WHERE i.linked_profileid = p.profileid)
ORDER BY p.last_login_at;
