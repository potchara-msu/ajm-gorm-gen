-- Demo schema for cmd/schema-gen. Load into an empty database:
--   psql -d schemagen_demo -f cmd/schema-gen/testdata/demo.sql
CREATE TABLE departments (
    id          serial PRIMARY KEY,
    name        text NOT NULL UNIQUE,
    description text                       -- NULL-able, no default
);

CREATE TABLE people (
    id        serial PRIMARY KEY,
    full_name text NOT NULL,
    born_on   date
);

CREATE TABLE employees (
    id            serial PRIMARY KEY,
    person_id     integer NOT NULL REFERENCES people (id),
    department_id integer REFERENCES departments (id),
    manager_id    integer REFERENCES employees (id),   -- self reference
    hired_at      timestamptz NOT NULL DEFAULT now()
);

-- unique FK  => HasOne on Employee
CREATE TABLE employee_profiles (
    employee_id integer PRIMARY KEY REFERENCES employees (id),
    bio         text
);

CREATE TABLE user_roles (
    id        serial PRIMARY KEY,
    person_id integer NOT NULL REFERENCES people (id),
    role_name text NOT NULL
);

CREATE TABLE categories (
    id        serial PRIMARY KEY,
    name      text NOT NULL,
    parent_id integer REFERENCES categories (id)
);

CREATE TABLE statuses (
    id    serial PRIMARY KEY,
    label text NOT NULL
);

CREATE TABLE projects (
    id          serial PRIMARY KEY,
    name        text NOT NULL,
    category_id integer REFERENCES categories (id),
    status_id   integer REFERENCES statuses (id)
);

-- two FKs to the same table => suffixed HasMany names
CREATE TABLE posts (
    id        serial PRIMARY KEY,
    title     text NOT NULL,
    author_id integer NOT NULL REFERENCES people (id),
    editor_id integer REFERENCES people (id)
);

-- pure join table => Many2Many on Employee and Project
CREATE TABLE employee_projects (
    employee_id integer NOT NULL REFERENCES employees (id),
    project_id  integer NOT NULL REFERENCES projects (id),
    PRIMARY KEY (employee_id, project_id)
);
