
-- name: AddToMailQueue :exec
INSERT INTO email_queue(emailtype, subject,  sentbyadmin, sentto, html, plain, pdf_attachment) VALUES
        ($1, $2, $3, $4, $5, $6, $7);

-- name: ClearSentMails :exec
DELETE FROM email_queue WHERE issent=true;

-- name: DeleteMailsCreatedBefore :execrows
-- DSGVO retention: queued/sent mails (incl. invoice PDFs) are purged after 90 days.
DELETE FROM email_queue WHERE created_at < $1;

-- name: AnonymizeMailsTo :exec
UPDATE email_queue SET sentto='geloescht', html='', plain='', pdf_attachment=NULL
WHERE lower(sentto) = lower(sqlc.arg(address)::varchar);

-- name: ClearAllMails :exec 
DELETE FROM email_queue;

-- name: GetUnsentMails :many
SELECT  emailid, subject, emailtype, sentto, html, plain, pdf_attachment, retry_count, wont_send FROM email_queue WHERE issent=false;

-- name: EmailQueueOverview :many
SELECT emailid, eq.created_at, emailtype, subject, a.firstname AS AdminFirstname , a.lastname AS AdminLastname , sentto, issent, retry_count, wont_send FROM email_queue eq
LEFT JOIN profile a on eq.sentbyadmin = a.profileid ORDER BY eq.created_at DESC
FETCH FIRST 500 ROWS ONLY;

-- name: EmailQueueAttachmentsOnly :many
-- Kept in lockstep with EmailQueueOverview (same ORDER BY + same limit) so
-- MailService can map attachment rows by index. Cap at the 500 newest mails.
SELECT emailid, pdf_attachment FROM email_queue eq ORDER BY eq.created_at DESC
FETCH FIRST 500 ROWS ONLY;

-- name: SetMailToSent :exec
UPDATE email_queue SET issent=true WHERE emailid=$1;

-- name: SetMailToWontSend :exec
UPDATE email_queue SET wont_send=true WHERE emailid=$1;

-- name: SetMailRetryCount :exec
UPDATE email_queue SET retry_count=$1 WHERE emailid=$2;

-- name: GetMailByID :one
SELECT * FROM email_queue WHERE emailid=$1;

-- name: GetPDFAttachment :one
SELECT pdf_attachment FROM email_queue WHERE emailid=$1;

-- name: GetHTMLMail :one
SELECT emailid, eq.created_at, emailtype,
       subject, a.firstname AS AdminFirstName, a.lastname AS AdminLastname,
       sentto,  html
FROM email_queue eq
LEFT JOIN profile a on eq.sentbyadmin = a.profileid WHERE emailid=$1;
