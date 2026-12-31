package handlers //handlers package

import (
	"context" //request-related information
	"database/sql" //provides the *sql.DB type 
	"encoding/json" //converts between Go values and json
	"net/http"
	"os" //to read environment variables
	"strings" //string functions
	"time" //creates JWT expiration time

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type contextKey string //store values safely inside Go's request context

const userIDKey contextKey = "userID" //used as the key when storing the logged in user's ID

type Server struct {
	//containing database connection
	DB *sql.DB
}

//constructor-style function, create a server with the database connection
func NewServer(db *sql.DB) *Server {
	return &Server{
		DB: db,
	}
}

//retrieve current user ID which is logged in - from the request context
func (s *Server) currentUserID(r *http.Request) int {
	id, _ := r.Context().Value(userIDKey).(int)
	return id
}

//functions to simplify workflows:

//sending JSON responses to browser
func writeJSON(
	w http.ResponseWriter,
	status int,
	value any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

//sending error responses
func writeError(
	w http.ResponseWriter,
	status int,
	message string,
) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

//receive a plain password and hashes it according to bcrypt
func hashPassword(password string) (string, error) {
	//convert to bytes first
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	return string(hash), err
}

//checking password when receive from browser during authentication. returns either true or false
func checkPassword(hash string, password string) bool {
	return bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	) == nil
}

//getting JWT secret to sign them
func jwtSecret() []byte {
	//gotten a secret; ran using: openssl rand -base64 32
    secret := os.Getenv("JWT_SECRET")

    if secret == "" {
        panic("JWT_SECRET environment variable is not set")
    }

    return []byte(secret)
}

//creating a JWT for a logged-in user
func createToken(userID int) (string, error) {
	//log out after expiry time runs out in 1 day
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	//signing with HS256 (a symmetric signing algorithm)
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(jwtSecret())
}

//Authentication middleware
//checking of tokens
func (s *Server) RequireAuth(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		//read authorisation header
		header := r.Header.Get("Authorization")

		if !strings.HasPrefix(header, "Bearer ") {
			writeError(
				w,
				http.StatusUnauthorized,
				"missing bearer token",
			)
			return
		}

		tokenString := strings.TrimPrefix(header, "Bearer ")
		//verification of token
		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (any, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}

				return jwtSecret(), nil
			},
		)

		if err != nil || !token.Valid {
			writeError(
				w,
				http.StatusUnauthorized,
				"invalid or expired token",
			)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			writeError(w, 401, "invalid token claims")
			return
		}
		//extract userID from the token
		userID, ok := claims["user_id"].(float64)
		if !ok {
			writeError(w, 401, "invalid user ID")
			return
		}

		//creating the context
		ctx := context.WithValue(
			r.Context(),
			userIDKey,
			int(userID),
		)

		next.ServeHTTP(
			w,
			r.WithContext(ctx),
		)
	})
}