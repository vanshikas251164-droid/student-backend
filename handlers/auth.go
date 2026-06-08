package handlers

import (
	"encoding/json" // used to read and send JSON data
	"net/http"      // used to handle web requests
	"os"            // used to read environment variables
	"time"          // used to set token expiry time

	"student-backend/db" // our database connection file

	"github.com/golang-jwt/jwt/v5"  // for creating login tokens
	"golang.org/x/crypto/bcrypt"    // for scrambling passwords
)

// SignupInput is what we expect from the signup form
type SignupInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginInput is what we expect from the login form
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Signup handles creating a new student account
func Signup(w http.ResponseWriter, r *http.Request) {

	// Step 1: Read the data sent from the signup form
	var input SignupInput
	json.NewDecoder(r.Body).Decode(&input)

	// Step 2: Check if all fields are filled
	if input.Name == "" || input.Email == "" || input.Password == "" {
		http.Error(w, "Please fill all fields", http.StatusBadRequest)
		return
	}

	// Step 3: Scramble the password before saving
	// bcrypt turns "mypassword123" into something unreadable
	// so even if database is hacked, passwords are safe
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	if err != nil {
		http.Error(w, "Error processing password", http.StatusInternalServerError)
		return
	}

	// Step 4: Save the new user in the database
	// role is always 'student' when someone signs up normally
	_, err = db.DB.Exec(
		"INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, $4)",
		input.Name, input.Email, string(hashedPassword), "student",
	)
	if err != nil {
		http.Error(w, "Email already exists or database error", http.StatusBadRequest)
		return
	}

	// Step 5: Send back success message
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Account created successfully!",
	})
}

// Login handles checking email and password
func Login(w http.ResponseWriter, r *http.Request) {

	// Step 1: Read email and password from request
	var input LoginInput
	json.NewDecoder(r.Body).Decode(&input)

	// Step 2: Find the user in database by email
	var id int
	var name, role, passwordHash string
	var domainID *int // pointer because domain_id can be NULL for students

	err := db.DB.QueryRow(
		"SELECT id, name, role, password_hash FROM users WHERE email = $1",
		input.Email,
	).Scan(&id, &name, &role, &passwordHash)

	if err != nil {
		http.Error(w, "Email not found", http.StatusUnauthorized)
		return
	}

	// Step 3: Check if password matches the scrambled one in database
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password))
	if err != nil {
		http.Error(w, "Wrong password", http.StatusUnauthorized)
		return
	}

	// Step 4: If password matches, get domain if user is domain admin
	if role == "domain_admin" {
		db.DB.QueryRow(
			"SELECT domain_id FROM admin_domains WHERE admin_id = $1",
			id,
		).Scan(&domainID)
	}

	// Step 5: Create a JWT token with user info inside it
	// this token is like a "login pass" - user sends it with every request
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId":   id,
		"name":     name,
		"role":     role,
		"domainId": domainID,
		"exp":      time.Now().Add(time.Hour * 24 * 7).Unix(), // expires in 7 days
	})

	// Step 6: Sign the token with our secret key
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		http.Error(w, "Error creating token", http.StatusInternalServerError)
		return
	}

	// Step 7: Send the token back to the user
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": tokenString,
		"role":  role,
		"name":  name,
	})
}