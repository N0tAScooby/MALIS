-- +migrate Up
-- +migrate StatementBegin
create table if not exists email_queue(
    emailid integer primary key generated always as identity,
    created_at timestamptz not null DEFAULT now(),
    emailtype varchar(1024) NOT NULL,
    subject varchar(1024) NOT NULL,
    sentbyadmin int,
    sentto varchar(1024) NOT NULL,
    html Text NOT NULL,
    plain Text NOT NULL,
    pdf_attachment Text,
    isSent bool NOT NULL DEFAULT false,
    retry_count INT NOT NULL DEFAULT 0,
    wont_send bool NOT NULL DEFAULT false,
    constraint fk_adminid foreign key(sentbyadmin) references profile(profileid) on delete SET NULL
);
-- +migrate StatementEnd

-- +migrate Down
-- +migrate StatementBegin
DROP TABLE IF EXISTS email_queue;
-- +migrate StatementEnd
