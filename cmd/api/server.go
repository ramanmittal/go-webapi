package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"go-school-api/internal/api/middlewares"
	"io"
	"log"
	"net/http"
	"strconv"
)

type user struct {
	Name string `json:"Name"`
	Age  int    `json:"Age"`
	City string `json:"City"`
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("home"))
}

func teacherHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("teacher"))
	w.Write([]byte("\n"))
	if r.Method == http.MethodGet {
		w.Write([]byte("Get method called"))
	}
	if r.Method == http.MethodPost {
		w.Write([]byte("MethodPost method called"))
		err := r.ParseForm()
		if err != nil {
			return
		}
		fmt.Println(r.Form)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return
		}
		defer r.Body.Close()
		var user1 user
		err = json.Unmarshal(body, &user1)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("User is", user1)
		}

	}
	if r.Method == http.MethodPut {
		w.Write([]byte("MethodPut method called"))
	}
	if r.Method == http.MethodDelete {
		w.Write([]byte("MethodDelete method called"))
	}
}
func studentsHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("students"))
}
func execsHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("execs"))
}
func main() {
	port := 8080
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/teacher", teacherHandler)
	mux.HandleFunc("/students", studentsHandler)
	mux.HandleFunc("/execs", execsHandler)
	cert := "cert.pem"
	key := "key.pem"
	tlsConfig := tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	server := http.Server{
		Addr:      ":" + strconv.Itoa(port),
		Handler:   middlewares.ResponseTime(mux),
		TLSConfig: &tlsConfig,
	}

	err := server.ListenAndServeTLS(cert, key)
	fmt.Printf("Server started at Port %d", port)
	if err != nil {
		log.Fatalln(err)
	}
}
