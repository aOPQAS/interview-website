create table if not exists student (
    id uuid,
    name text not null default 'john',
    lastname text not null default 'doe',

    level int not null default 1,
    experience int not null default 0,

    created_at numeric not null default extract(epoch from now()),
    updated_at numeric not null default extract(epoch from now())
)
