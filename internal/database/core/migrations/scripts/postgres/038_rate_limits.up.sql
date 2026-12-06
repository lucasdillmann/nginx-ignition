create table rate_limit (
    id uuid not null,
    name varchar(256) not null,
    enabled boolean not null,
    dry_run boolean not null,
    no_delay boolean not null,
    log_level varchar(16) not null,
    tracking_mode varchar(32) not null,
    custom_tracking_key varchar(256),
    rate_limit integer not null,
    rate_unit varchar(16) not null,
    burst integer not null,
    zone_size_mb integer not null,
    rejection_status_code integer not null,
    constraint pk_rate_limit primary key (id),
    constraint uk_rate_limit_name unique (name)
);

create table host_rate_limit (
    host_id uuid not null,
    rate_limit_id uuid not null,
    sort_order integer not null default 0,
    constraint pk_host_rate_limit primary key (host_id, rate_limit_id),
    constraint fk_host_rate_limit_host foreign key (host_id) references host (id) on delete cascade,
    constraint fk_host_rate_limit_rate_limit foreign key (rate_limit_id) references rate_limit (id)
);

create index idx_host_rate_limit_host_id on host_rate_limit (host_id);
create index idx_host_rate_limit_rate_limit_id on host_rate_limit (rate_limit_id);

create table host_route_rate_limit (
    host_route_id uuid not null,
    rate_limit_id uuid not null,
    sort_order integer not null default 0,
    constraint pk_host_route_rate_limit primary key (host_route_id, rate_limit_id),
    constraint fk_host_route_rate_limit_route foreign key (host_route_id) references host_route (id) on delete cascade,
    constraint fk_host_route_rate_limit_rate_limit foreign key (rate_limit_id) references rate_limit (id)
);

create index idx_host_route_rate_limit_host_route_id on host_route_rate_limit (host_route_id);
create index idx_host_route_rate_limit_rate_limit_id on host_route_rate_limit (rate_limit_id);

alter table "user" add column rate_limits_access_level varchar(32) not null default 'NO_ACCESS';

update "user" set rate_limits_access_level = 'READ_WRITE';

alter table "user" alter column rate_limits_access_level drop default;
