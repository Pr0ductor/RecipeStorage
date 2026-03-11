CREATE TABLE categories (
                            id SERIAL PRIMARY KEY,
                            name VARCHAR(100) NOT NULL UNIQUE,
                            slug VARCHAR(100) NOT NULL UNIQUE
);

CREATE TABLE recipes (
                         id SERIAL PRIMARY KEY,
                         title VARCHAR(200) NOT NULL,
                         description TEXT,
                         prep_time INTEGER,
                         cook_time INTEGER,
                         difficulty VARCHAR(20),
                         created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                         updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE ingredients (
                             id SERIAL PRIMARY KEY,
                             recipe_id INTEGER NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
                             name VARCHAR(200) NOT NULL,
                             amount VARCHAR(50),
                             unit VARCHAR(50)
);

CREATE TABLE steps (
                       id SERIAL PRIMARY KEY,
                       recipe_id INTEGER NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
                       description TEXT NOT NULL,
                       order_index INTEGER NOT NULL,
                       timer INTEGER
);

CREATE TABLE recipe_categories (
                                   recipe_id INTEGER NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
                                   category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
                                   PRIMARY KEY (recipe_id, category_id)
);