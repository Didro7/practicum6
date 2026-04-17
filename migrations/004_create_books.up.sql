CREATE TABLE books (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    author_id INT REFERENCES authors(id),
    category_id INT REFERENCES categories(id),
    price NUMERIC(10,2) CHECK (price > 0)
);