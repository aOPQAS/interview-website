delete from student where name in (
    'egor',
    'yarik'
)

delete from mentor where name in (
    'Melisa',
    'Donald'
)
delete from course where name in (
  'Machine Learning with Python',
  'GoLang for Beginners'
);
delete from chapter where name in (
  'Сross-validation in machine learning',
  'Introduction to Go'
);
delete from theme where name in (
  'What are the types of machine learning?',
  'Go Data Types'
);
delete from question where name in (
  'what are metrics in machine learning?',
  'What is a variable in Go?'
);