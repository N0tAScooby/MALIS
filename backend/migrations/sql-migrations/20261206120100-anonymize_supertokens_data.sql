-- +migrate Up

-- +migrate StatementBegin
DO $$
DECLARE
    t text;
BEGIN
    IF to_regclass('supertokens_emailpassword_users') IS NOT NULL THEN
        UPDATE supertokens_emailpassword_users SET password_hash = ''
        WHERE password_hash IS DISTINCT FROM '';

        UPDATE supertokens_emailpassword_users seu
        SET email = 'geloescht-' || seu.user_id || '@invalid'
        WHERE seu.email NOT LIKE 'geloescht-%@invalid'
          AND (
            NOT EXISTS (SELECT 1 FROM profile p WHERE p.supertokens_userid = seu.user_id)
            OR EXISTS (
                SELECT 1 FROM profile p
                JOIN oidc_identity i ON i.linked_profileid = p.profileid
                WHERE p.supertokens_userid = seu.user_id
            )
          );
    END IF;

    FOREACH t IN ARRAY ARRAY[
        'supertokens_session_info',
        'supertokens_emailpassword_pswd_reset_tokens',
        'supertokens_emailverification_tokens',
        'supertokens_emailverification_verified_emails',
        'supertokens_user_last_active'
    ] LOOP
        IF to_regclass(t) IS NOT NULL THEN
            EXECUTE format('DELETE FROM %I', t);
        END IF;
    END LOOP;
END
$$;
-- +migrate StatementEnd

-- +migrate Down
-- irreversible (anonymized data cannot be restored)
-- +migrate StatementBegin
SELECT 1;
-- +migrate StatementEnd
