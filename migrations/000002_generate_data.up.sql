insert into student (id, name, lastname, level, experience) values (gen_random_uuid(), 'egor', 'pugachev', 4, 50);
insert into student (id, name, lastname, level, experience) values (gen_random_uuid(), 'yarik', 'asd', 2, 50);

insert into mentor (id, name, lastname, experience) values (gen_random_uuid(), 'Melisa', 'O Neil', '5 years');

insert into mentor (id, name, lastname, experience) values (gen_random_uuid(), 'Donald', 'Trump', '1 year');

insert into course (id, name, course_price) values (gen_random_uuid(), 'Machine Learning with Python', 2000);
insert into course (id, name, course_price) values (gen_random_uuid(), 'GoLang for Beginners', 1500);

insert into chapter (id, idx, course_id, name) values (gen_random_uuid(), '2', 'course_id_1', 'Сross-validation in machine learning');
insert into chapter (id, idx, course_id, name) values (gen_random_uuid(), '11', 'course_id_2', 'Introduction to Go');

insert into theme (id, idx, chapter_id, name) values (gen_random_uuid(), '1', 'course_id_1', 'What are the types of machine learning?');
insert into theme (id, idx, chapter_id, name) values (gen_random_uuid(), '13', 'course_id_2', 'Go Data Types');

insert into question (id, idx, theme_id, name) values (gen_random_uuid(), '1', 'theme_id_1', 'what are metrics in machine learning?');
insert into question (id, idx, theme_id, name) values (gen_random_uuid(), '9', 'theme_id_2', 'What is a variable in Go?');
