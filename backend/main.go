package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)
// Shared by the login and callback handlers you'll add next.
var oauthConfig *oauth2.Config

func loadOAuthConfig(path string) (*oauth2.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	cfg, err := google.ConfigFromJSON(data, "https://www.googleapis.com/auth/gmail.readonly")
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server is running")
}

func loginHandler(){
	
}

func main() {
	var err error
	oauthConfig, err = loadOAuthConfig("credentials.json")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("redirect URL:", oauthConfig.RedirectURL)

	http.HandleFunc("/", helloHandler)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}