# Verified Student Portal

A portal where students submit records from their college life, domain admins verify them, and master admin can generate verified student reports (PDF).

## Tech Stack

- **Backend:** Go (Golang)
- **Frontend:** Next.js
- **Database:** PostgreSQL

## Setup Instructions

### Prerequisites
- Go installed
- Node.js installed
- PostgreSQL installed and running

### 1. Database Setup

```bash
psql postgres
CREATE DATABASE student_portal;
\c student_portal

CREATE TABLE users (
  id SERIAL PRIMARY KEY,
  name VARCHAR(100),
  email VARCHAR(100) UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  role VARCHAR(20) DEFAULT 'student'
);

CREATE TABLE domains (
  id SERIAL PRIMARY KEY,
  name VARCHAR(10) NOT NULL
);

INSERT INTO domains (name) VALUES ('GnS'), ('AnC'), ('SnT'), ('MnC');

CREATE TABLE admin_domains (
  admin_id INTEGER REFERENCES users(id),
  domain_id INTEGER REFERENCES domains(id)
);

CREATE TABLE records (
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
```

### 2. Backend Setup

```bash
cd student-backend
go mod tidy
DATABASE_URL="postgresql://youruser@localhost:5432/student_portal?sslmode=disable" JWT_SECRET="mysecretkey123" go run main.go
```

### 3. Frontend Setup

```bash
cd student-portal
npm install
npm run dev
```

### 4. Sample Login Credentials

| Role | Email | Password |
|------|-------|----------|
| Master Admin | master@admin.com | password |
| Student | vanshika@test.com | test123 |

## Features

- Student signup/login
- Submit verification records under GnS, AnC, SnT, MnC
- Domain admin approves/rejects records from their domain only
- Master admin creates domain admins
- Verified student card shows only approved records
- Master admin can download PDF report of any student
