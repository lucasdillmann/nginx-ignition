alter table "user" add column login_failed_attempts integer not null default 0;
alter table "user" add column locked_until timestamp with time zone;
