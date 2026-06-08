CREATE TABLE IF NOT EXISTS users (
  id SERIAL PRIMARY KEY,
  name VARCHAR(100),
  email VARCHAR(100) UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  role VARCHAR(20) DEFAULT 'student'
);

CREATE TABLE IF NOT EXISTS domains (
  id SERIAL PRIMARY KEY,
  name VARCHAR(10) NOT NULL
);

INSERT INTO domains (name) VALUES ('GnS'), ('AnC'), ('SnT'), ('MnC') ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS admin_domains (
  admin_id INTEGER REFERENCES users(id),
  domain_id INTEGER REFERENCES domains(id)
);

CREATE TABLE IF NOT EXISTS records (
  id SERIAL PRIMARY KEY,
  student_id INTEGER REFERENCES users(id),
  domain_id INTEGER REFERENCES domains(id),
  title VARCHAR(200),
  description TEXT,
  date DATE,
  proof_link TEXT,
  status VARCHAR(20) DEFAULT 'pending',
  remarks TEXT,
  created_at TIMESTAMP DEFAULT NOW()
);
