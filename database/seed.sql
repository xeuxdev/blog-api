-- Seed script for the database
-- Clear existing data
TRUNCATE TABLE posts, users RESTART IDENTITY CASCADE;

-- Insert sample users
INSERT INTO users (email, full_name, password) VALUES
('alice@example.com', 'Alice Smith', 'password123'),
('bob@example.com', 'Bob Jones', 'password123'),
('charlie@example.com', 'Charlie Brown', 'password123');

-- Insert sample posts
INSERT INTO posts (title, preview, content, user_id) VALUES
('First Blog Post', 'This is a preview of the first post.', 'This is the complete content of the first blog post. It goes into much more detail about the topic at hand.', 1),
('Learning Go', 'Go is an awesome language.', 'In this post, we will explore the wonderful features of the Go programming language, like goroutines and channels.', 1),
('PostgreSQL Tips', 'How to optimize your queries.', 'Here are some tips for optimizing PostgreSQL queries. Make sure you use indexes appropriately and avoid SELECT *.', 2),
('Dockerizing Your App', 'A short guide to Docker.', 'Docker helps you package your application and its dependencies into a standardized unit for software development.', 3);
