package controllers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"lab-borrow/backend/data"
	"lab-borrow/backend/models"
)

type authRequest struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type authResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func hashPassword(password, salt string) string {
	sum := sha256.Sum256([]byte(password + salt))
	return hex.EncodeToString(sum[:])
}

func makeSalt() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var request authRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	if request.Name == "" || request.Email == "" || request.Password == "" {
		http.Error(w, `{"error":"Name, email, and password are required"}`, http.StatusBadRequest)
		return
	}
	if len(request.Password) < 6 {
		http.Error(w, `{"error":"Password must be at least 6 characters"}`, http.StatusBadRequest)
		return
	}
	if request.ConfirmPassword != "" && request.Password != request.ConfirmPassword {
		http.Error(w, `{"error":"Passwords do not match"}`, http.StatusBadRequest)
		return
	}

	data.Mu.Lock()
	defer data.Mu.Unlock()
	for _, user := range data.Users {
		if user.Email == request.Email {
			http.Error(w, `{"error":"Email is already registered"}`, http.StatusConflict)
			return
		}
	}

	salt, err := makeSalt()
	if err != nil {
		http.Error(w, `{"error":"Could not create account"}`, http.StatusInternalServerError)
		return
	}
	id := 1
	for _, user := range data.Users {
		if user.ID >= id {
			id = user.ID + 1
		}
	}
	user := models.User{
		ID:           id,
		Name:         request.Name,
		Email:        request.Email,
		PasswordHash: hashPassword(request.Password, salt),
		PasswordSalt: salt,
	}
	data.Users = append(data.Users, user)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(authResponse{ID: user.ID, Name: user.Name, Email: user.Email})
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	for _, user := range data.Users {
		if user.Email == request.Email {
			expected := hashPassword(request.Password, user.PasswordSalt)
			if subtle.ConstantTimeCompare([]byte(expected), []byte(user.PasswordHash)) == 1 {
				json.NewEncoder(w).Encode(authResponse{ID: user.ID, Name: user.Name, Email: user.Email})
				return
			}
			break
		}
	}

	http.Error(w, `{"error":"Email or password is incorrect"}`, http.StatusUnauthorized)
}
