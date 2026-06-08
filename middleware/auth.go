package middleware

import (
	"context"        // used to pass data between functions
	"net/http"       // used to handle web requests
	"os"             // used to read environment variables
	"strings"        // used to split the token from header

	"github.com/golang-jwt/jwt/v5" // our JWT package
)

// This is a custom type to store user info in the request
type contextKey string
const UserKey contextKey = "user"

// CheckAuth is our security guard function
// it runs before any protected route
func CheckAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Step 1: Get the token from the request header
		// it looks like: "Bearer eyJhbGc..."
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "No login token provided", http.StatusUnauthorized)
			return
		}

		// Step 2: Remove the word "Bearer " to get just the token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Step 3: Verify the token is valid and not fake
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Step 4: Get user info from the token
		claims := token.Claims.(jwt.MapClaims)

		// Step 5: Pass user info to the next handler
		ctx := context.WithValue(r.Context(), UserKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CheckRole makes sure only certain roles can access certain routes
// for example only master_admin can create domain admins
func CheckRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Get user info we stored in Step 5 above
		claims := r.Context().Value(UserKey).(jwt.MapClaims)
		userRole := claims["role"].(string)

		// If role doesn't match, block access
		if userRole != role {
			http.Error(w, "You don't have permission to do this", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}