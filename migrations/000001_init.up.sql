create table if not exists student (
    id uuid,
    name text not null default 'john',
    lastname text not null default 'doe',

    level int not null default 1,
    experience int not null default 0,

    email text not null unique,
    password text not null,
    personal_access_token text not null unique,

    referall_link text not null unique,
    referall_clicks int not null default 0,

    completed_project_count int not null default 0,

    check_quest text not null unique,
    completed_quest_count int not null default 0,

    completed_test_count int not null default 0,

    check_quiz_count text not null unique,
    completed_quiz_count int not null default 0,

    created_at numeric not null default extract(epoch from now()),
    updated_at numeric not null default extract(epoch from now())
)

create table if not exists mentor (
    id uuid,
    name text not null default 'john',
    lastname text not null default 'doe',
    image_url text not null default '',

    occupation text not null default 'backend',
    company_name text not null default 'yandex',
    grade text not null default 'senior',
    experience text not null default '3 years',
    description text not null default 'talented backend developer',

    skills text[] not null default '{golang, backend}',
    services text[] not null default '{cv, work}',

    price_for_service int not null default 100,

    created_at numeric not null default extract(epoch from now()),
    updated_at numeric not null default extract(epoch from now())
)

create table if not exists course (
    id uuid,
    name text not null default 'golang',
    description text not null default 'golang course',
    image_url text not null default '',

    course_price numeric not null default 0
)

create table if not exists chapter (
    id uuid,
    idx text not null default '1',
    course_id text not null default '1',
    name text not null default 'concurrency',
    description text not null default 'all about concurrency'
)

create table if not exists theme (
    id uuid,
    idx text not null default '1',
    chapter_id text not null default '1',
    name text not null default 'name',
    description text not null default 'description'
)

create table if not exists question (
    id uuid,
    idx text not null default '1',
    theme_id text not null default '1',
    name text not null default 'name',
    description text not null default 'description',
    answer text not null default 'answer'
)

create table if not exists student_activity (
    id uuid,
    student_id uuid,
    activity_type text,
    experience_increment int,
    is_lvl_up boolean,

    created_at timestamp default now()
)

create table if not exists history (
    id serial primary key,
    chat_id int not null references chat (id),
    sender text not null, -- отправитель сообщения
    sent_at timestamp default now(),
    message text not null,
)

create table if not exists chat (
    id serial primary key,
    members ARRAY::TEXT created_at timestamp default now()
)

create extension if not exists "uuid-ossp";
