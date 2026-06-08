# DESIGN.md

## 1. How did you design the database for users, domains, verification requests, and verified records?

I used 4 tables:

- **users** — stores all users (students, domain admins, master admin) with a `role` column to differentiate them. Passwords are never stored as plain text — they are hashed using bcrypt before saving.

- **domains** — stores the 4 fixed domains: GnS, AnC, SnT, MnC. These are inserted once and never change.

- **admin_domains** — links a domain admin to their assigned domain. When a domain admin logs in, their domain_id is read from this table and stored in their JWT token.

- **records** — stores all verification requests submitted by students. Each record has a student_id, domain_id, title, description, date, proof_link, status (pending/approved/rejected), and remarks.

## 2. How do you ensure a domain admin can verify only their assigned domain?

When a domain admin logs in, their assigned domain_id is fetched from the admin_domains table and stored inside their JWT token.

Every time they try to approve/reject a record, the backend reads the domain_id from their token and adds a WHERE clause to the SQL query:

```sql
UPDATE records SET status = $1, remarks = $2 
WHERE id = $3 AND domain_id = $4
```

The domain_id comes from their token, not from the frontend. So even if someone tries to manipulate the request, they cannot approve records from another domain. This check happens at the backend level.

## 3. How do you generate the student verified card and PDF report from the stored data?

**Verified Card:** When anyone visits /api/student/{id}/card, the backend runs a SQL query that fetches only records where status = 'approved' for that student. This is a public endpoint — no login required.

**PDF Report:** The master admin can click "Download PDF" for any student. The backend uses the gofpdf library to generate a PDF containing the student's name, email, and all their approved records. The PDF is sent directly as a download response from the Go server.
