package main

import (
	"crypto/sha256"
	//"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
)

var datas = map[string]string{
	"Kenshin": hashString("samurai123"),
	"Alice":   hashString("hello456"),
	"Bob":     hashString("bob789"),
}
var userRoles = map[string][]string{
	"Kenshin": {"admin"},
	"Alice":   {"user"},
	"Bob":     {"user", "moderator"},
}
var rolePermissions = map[string][]string{
	"admin":     {"read", "write", "delete"},
	"user":      {"read"},
	"moderator": {"read", "delete"},
}

func deleteHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodDelete {
		http.Error(res, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	login, password, ok := req.BasicAuth()
	if !ok {
		res.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(res, "getting data from Basic Auth failed", http.StatusUnauthorized)
		return
	}
	if !authenticate(login, password, datas) {
		res.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(res, "authenticate failed", http.StatusUnauthorized)
		return
	}
	if !authorize(login, "delete", userRoles, rolePermissions) {
		http.Error(res, "authorize failed", http.StatusForbidden)
		return
	}
	res.Write([]byte("Access granted"))
}

func writeHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	login, password, ok := req.BasicAuth()
	if !ok {
		res.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(res, "getting data from Basic Auth failed", http.StatusUnauthorized)
		return
	}
	if !authenticate(login, password, datas) {
		res.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(res, "authenticate failed", http.StatusUnauthorized)
		return
	}
	if !authorize(login, "write", userRoles, rolePermissions) {
		http.Error(res, "authorize failed", http.StatusForbidden)
		return
	}
	res.Write([]byte("Access granted"))
}
func readHandler(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(res, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	login, password, ok := req.BasicAuth()
	if !ok {
		res.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(res, "getting data from Basic Auth failed", http.StatusUnauthorized)
		return
	}
	if !authenticate(login, password, datas) {
		res.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
		http.Error(res, "authenticate failed", http.StatusUnauthorized)
		return
	}
	if !authorize(login, "read", userRoles, rolePermissions) {
		http.Error(res, "authorize failed", http.StatusForbidden)
		return
	}
	res.Write([]byte("Access granted"))
}
func authorize(login, permission string, userRoles, rolePermissions map[string][]string) bool {
	roles, ok := userRoles[login]
	if !ok {
		return false
	}
	for _, v := range roles {
		permissions, ok := rolePermissions[v]
		if !ok {
			continue
		}
		for s := range permissions {
			if permission == permissions[s] {
				return true
			}
		}
	}
	return false
}
func authenticate(login, password string, users map[string]string) bool {
	value, ok := users[login]
	if !ok {
		return false
	}
	hash := hashString(password)
	return hash == value
}
func hashString(str string) string {
	hash := sha256.Sum256([]byte(str))
	hex := hex.EncodeToString(hash[:])

	return hex
}

/*func encodeCredentials(login, password string) string {
	data := base64.StdEncoding.EncodeToString(
		[]byte(login + ":" + password))

	return data
}

func decodeCredentials(encoded string) (string, error) {
	decodeData, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}

	return string(decodeData), nil
}*/

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/read", readHandler)
	mux.HandleFunc("/write", writeHandler)
	mux.HandleFunc("/delete", deleteHandler)

	fmt.Println("server started at http://localhost:8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}

}
