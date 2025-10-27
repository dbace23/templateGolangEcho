INSERT INTO authors (first_name, last_name) VALUES
('George','Orwell'),
('Jane','Austen')
ON CONFLICT DO NOTHING;

 
INSERT INTO genres (name) VALUES
('Fiction'), ('Classic'), ('Romance')
ON CONFLICT DO NOTHING;
 
INSERT INTO books (title, description, min_age_restriction, cover_url, author_id, created_at, updated_at)
VALUES
('1984','Dystopian novel',12,'https://example.com/1984.jpg',1, now(), now()),
('Pride and Prejudice','Classic romance',10,'https://example.com/pnp.jpg',2, now(), now())
ON CONFLICT DO NOTHING;

 
INSERT INTO book_genres (book_id, genre_id)
VALUES (4, 11),
(3,10)
ON CONFLICT DO NOTHING;