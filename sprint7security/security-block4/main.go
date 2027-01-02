package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("kenshin_secret_key")
var Users = map[string]string{
	"Kenshin": "samurai123",
	"Bob":     "bob123",
}
var UsersRoles = map[string]string{
	"Kenshin": "admin",
	"Bob":     "user",
}

type Response struct {
	Token string `json:"token"`
}

type Data struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func getSecret(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	header := req.Header.Get("Authorization")
	cleanHeader := strings.Split(header, " ")
	if len(cleanHeader) != 2 {
		http.Error(res, "incorrect input", http.StatusUnauthorized)
		return
	}
	if cleanHeader[0] != "Bearer" {
		http.Error(res, "unsupported header", http.StatusUnauthorized)
		return
	}
	login, role, err := getUserFromToken(cleanHeader[1], secret)
	if err != nil {
		http.Error(res, "getUserFromToken failed", http.StatusUnauthorized)
		return
	}
	if role != "admin" {
		http.Error(res, "you need to be admin", http.StatusForbidden)
		return
	}

	output := fmt.Sprintf("Welcome, %s! Access granted.", login)
	res.Write([]byte(output))
}
func postLogin(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var datas Data
	if err := json.NewDecoder(req.Body).Decode(&datas); err != nil {
		http.Error(res, "incorrect JSON", http.StatusBadRequest)
		return

	}
	if datas.Login == "" || datas.Password == "" {
		http.Error(res, "invalid input", http.StatusBadRequest)
		return
	}
	userPassword, ok := Users[datas.Login]
	if !ok {
		http.Error(res, "undefined user", http.StatusUnauthorized)
		return
	}
	if userPassword != datas.Password {
		http.Error(res, "incorrect password", http.StatusUnauthorized)
		return
	}

	createdToken, err := createUserToken(datas.Login, UsersRoles[datas.Login], secret)
	if err != nil {
		http.Error(res, "token creation has failed", http.StatusInternalServerError)
		return
	}
	response := Response{
		Token: createdToken,
	}
	jsonData, err := json.Marshal(response)
	if err != nil {
		http.Error(res, "json marshal has failed", http.StatusInternalServerError)
		return
	}

	res.Header().Set("Content-type", "application/json")
	res.Write(jsonData)
}
func getUserFromToken(tokenString string, secret []byte) (string, string, error) {
	parsedToken, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return "", "", err
	}
	if !parsedToken.Valid {
		return "", "", fmt.Errorf("validation token error")
	}
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", fmt.Errorf("error getting claims")
	}
	login, ok := claims["login"].(string)
	if !ok {
		return "", "", fmt.Errorf("error getting login")
	}
	role, ok := claims["role"].(string)
	if !ok {
		return "", "", fmt.Errorf("error getting role")
	}

	return login, role, nil
}

func createUserToken(login string, role string, secret []byte) (string, error) {
	claims := jwt.MapClaims{
		"login": login,
		"role":  role,
		"exp":   time.Now().Add(time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(secret)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/login", postLogin)
	mux.HandleFunc("/secret", getSecret)

	err := http.ListenAndServe("127.0.0.1:8080", mux)
	if err != nil {
		panic(err)
	}
}
