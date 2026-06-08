package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"student-backend/db"
	"student-backend/middleware"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

type RecordInput struct {
	Title       string  `json:"title"`
	DomainID    int     `json:"domain_id"`
	Description string  `json:"description"`
	Date        *string `json:"date"`
	ProofLink   string  `json:"proof_link"`
}

func SubmitRecord(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserKey).(jwt.MapClaims)
	studentID := int(claims["userId"].(float64))

	var input RecordInput
	json.NewDecoder(r.Body).Decode(&input)

	if input.Title == "" || input.DomainID == 0 || input.Description == "" {
		http.Error(w, "Please fill all fields", http.StatusBadRequest)
		return
	}

	_, err := db.DB.Exec(
		`INSERT INTO records (student_id, domain_id, title, description, date, proof_link, status) VALUES ($1, $2, $3, $4, $5, $6, 'pending')`,
		studentID, input.DomainID, input.Title, input.Description, input.Date, input.ProofLink,
	)
	if err != nil {
		http.Error(w, "Error saving record: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Record submitted successfully!"})
}

func GetMyRecords(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserKey).(jwt.MapClaims)
	studentID := int(claims["userId"].(float64))

	rows, err := db.DB.Query(
		`SELECT r.id, r.title, d.name as domain, r.description, r.date, r.proof_link, r.status, r.remarks 
		FROM records r JOIN domains d ON r.domain_id = d.id
		WHERE r.student_id = $1 ORDER BY r.created_at DESC`,
		studentID,
	)
	if err != nil {
		http.Error(w, "Error getting records", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var records []map[string]interface{}
	for rows.Next() {
		var id, title, domain, description, proofLink, status string
		var date, remarks *string
		rows.Scan(&id, &title, &domain, &description, &date, &proofLink, &status, &remarks)
		records = append(records, map[string]interface{}{
			"id": id, "title": title, "domain": domain,
			"description": description, "date": date,
			"proof_link": proofLink, "status": status, "remarks": remarks,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(records)
}

func GetDomainRecords(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserKey).(jwt.MapClaims)
	domainIDFloat, ok := claims["domainId"].(float64)
	if !ok {
		http.Error(w, "No domain assigned to you", http.StatusForbidden)
		return
	}
	domainID := int(domainIDFloat)

	rows, err := db.DB.Query(
		`SELECT r.id, u.name as student_name, r.title, r.description, r.date, r.proof_link, r.status, r.remarks
		FROM records r JOIN users u ON r.student_id = u.id
		WHERE r.domain_id = $1 ORDER BY r.created_at DESC`,
		domainID,
	)
	if err != nil {
		http.Error(w, "Error getting records", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var records []map[string]interface{}
	for rows.Next() {
		var id, studentName, title, description, proofLink, status string
		var date, remarks *string
		rows.Scan(&id, &studentName, &title, &description, &date, &proofLink, &status, &remarks)
		records = append(records, map[string]interface{}{
			"id": id, "student_name": studentName, "title": title,
			"description": description, "date": date,
			"proof_link": proofLink, "status": status, "remarks": remarks,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(records)
}

func UpdateRecord(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(middleware.UserKey).(jwt.MapClaims)
	domainIDFloat, ok := claims["domainId"].(float64)
	if !ok {
		http.Error(w, "No domain assigned", http.StatusForbidden)
		return
	}
	domainID := int(domainIDFloat)

	vars := mux.Vars(r)
	recordID := vars["id"]

	var input struct {
		Status  string `json:"status"`
		Remarks string `json:"remarks"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	if input.Status != "approved" && input.Status != "rejected" {
		http.Error(w, "Status must be approved or rejected", http.StatusBadRequest)
		return
	}

	result, err := db.DB.Exec(
		`UPDATE records SET status = $1, remarks = $2 WHERE id = $3 AND domain_id = $4`,
		input.Status, input.Remarks, recordID, domainID,
	)
	if err != nil {
		http.Error(w, "Error updating record", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Record not found or not in your domain", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Record updated successfully!"})
}

func GetAllStudents(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query(`SELECT id, name, email FROM users WHERE role = 'student'`)
	if err != nil {
		http.Error(w, "Error getting students", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var students []map[string]interface{}
	for rows.Next() {
		var id int
		var name, email string
		rows.Scan(&id, &name, &email)
		students = append(students, map[string]interface{}{"id": id, "name": name, "email": email})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

func GetVerifiedCard(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	studentID := vars["id"]

	var studentName string
	err := db.DB.QueryRow("SELECT name FROM users WHERE id = $1", studentID).Scan(&studentName)
	if err != nil {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	rows, err := db.DB.Query(
		`SELECT r.title, d.name as domain, r.description, r.date, r.proof_link
		FROM records r JOIN domains d ON r.domain_id = d.id
		WHERE r.student_id = $1 AND r.status = 'approved' ORDER BY r.date DESC`,
		studentID,
	)
	if err != nil {
		http.Error(w, "Error getting records", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var records []map[string]interface{}
	for rows.Next() {
		var title, domain, description, proofLink string
		var date *string
		rows.Scan(&title, &domain, &description, &date, &proofLink)
		records = append(records, map[string]interface{}{
			"title": title, "domain": domain,
			"description": description, "date": date, "proof_link": proofLink,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"student": studentName, "records": records})
}

func CreateDomainAdmin(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		DomainID int    `json:"domain_id"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	if err != nil {
		http.Error(w, "Error processing password", http.StatusInternalServerError)
		return
	}

	var adminID int
	err = db.DB.QueryRow(
		`INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, 'domain_admin') RETURNING id`,
		input.Name, input.Email, string(hashedPassword),
	).Scan(&adminID)
	if err != nil {
		http.Error(w, "Email already exists", http.StatusBadRequest)
		return
	}

	_, err = db.DB.Exec(
		"INSERT INTO admin_domains (admin_id, domain_id) VALUES ($1, $2)",
		adminID, input.DomainID,
	)
	if err != nil {
		http.Error(w, "Error assigning domain", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Domain admin created successfully!"})
}

var _ = strconv.Itoa
