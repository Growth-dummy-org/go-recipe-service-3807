package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Recipe is the core entity (build variant 4).
type Recipe struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Tags string `json:"tags"`
}

var items = []Recipe{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting recipe service, pw=" + dbPassword)
	http.HandleFunc("/recipes", listHandler)
	http.ListenAndServe(":8084", nil) // error ignored (smell)
}
