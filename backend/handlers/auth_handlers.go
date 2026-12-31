//the file handles:
//POST /api/auth/register (registration of new user)
//POST /api/auth/login (login of existing user)

package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend/models" //import in models required
)

//POST /api/auth/register
func (s *Server) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	//input of form
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	//reads the JSON request body and fills in input
	if json.NewDecoder(r.Body).Decode(&input) != nil {
		writeError(w, 400, "invalid JSON")
		return
	}

	//below codes are used to validate registration
	input.Username = strings.TrimSpace(input.Username)

	if len(input.Username) < 3 {
		writeError(w, 400, "username must have at least 3 characters")
		return
	}

	if len(input.Password) < 8 {
		writeError(w, 400, "password must have at least 8 characters")
		return
	}

	//hash the password to check in server.go for authentication
	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		writeError(w, 500, "could not hash password")
		return
	}

	//insert password hash only
	result, err := s.DB.Exec(
		"INSERT INTO users(username, password_hash) VALUES(?, ?)",
		input.Username,
		passwordHash,
	)

	//user has already been registered, hence an error
	if err != nil {
		writeError(w, 409, "username already exists")
		return
	}

	//note: after inserting the user, SQLite generates an ID.
	id, _ := result.LastInsertId()
	token, _ := createToken(int(id)) //create JWT token

	//token created that is linked to the registered user is to be returned back to react
	writeJSON(w, 201, map[string]any{
		"token": token,
		"user": models.User{
			ID:       int(id),
			Username: input.Username,
		},
	})
}

//POST /api/auth/login
func (s *Server) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if json.NewDecoder(r.Body).Decode(&input) != nil {
		writeError(w, 400, "invalid JSON")
		return
	}

	var id int
	var passwordHash string

	//queries the database to check if user already exists
	err := s.DB.QueryRow(
		"SELECT id, password_hash FROM users WHERE username = ?",
		input.Username,
	).Scan(&id, &passwordHash)
	
	//either user doesnt exist or incorrect matching hashes
	if err != nil ||
		!checkPassword(passwordHash, input.Password) {
		writeError(w, 401, "invalid username or password")
		return
	}

	//creation of a new JWT token linked to the user
	token, _ := createToken(id)

	//token sent back to react
	writeJSON(w, 200, map[string]any{
		"token": token,
		"user": models.User{
			ID:       id,
			Username: input.Username,
		},
	})
}