package main

import (
	"fmt"
	"log"
	"HandleFunc_sf_api_client/internal/handlers/salesforce"
	"net/http"

	my_api_client "github.com/AltF4Max/sf_api_client"
)

func main() {
	apiClient, err := my_api_client.NewAPIClientMax()
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	defer apiClient.Close()

	caseHandler := salesforce.NewCaseHandler(apiClient)

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/salesforce/case", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			caseHandler.GetCaseHandler(w, r)
		case "POST":
			caseHandler.CreateCaseHandler(w, r)
		default:
			http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/api/salesforce/query", func(w http.ResponseWriter, r *http.Request) {
		caseHandler.QueryHandler(w, r)
	})
	http.HandleFunc("/api/salesforce/email", func(w http.ResponseWriter, r *http.Request) {
		caseHandler.EmailMessageHandler(w, r)
	})
	http.HandleFunc("/api/salesforce/create_attachment", func(w http.ResponseWriter, r *http.Request) {
		caseHandler.CreateAttachmentHandler(w, r)
	})
	port := ":8080"
	fmt.Printf("  - http://localhost%s/ (Home page)\n", port)
	fmt.Printf("  - http://localhost%s/api/salesforce/case (GetCase)\n", port)
	fmt.Printf("  - http://localhost%s/api/salesforce/query (Query)\n", port)

	log.Fatal(http.ListenAndServe(port, nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `
	<!DOCTYPE html>
	<html>
	<head>
		<title>Go Web Server</title>
		<style>
			body { font-family: Arial, sans-serif; max-width: 800px; margin: 0 auto; padding: 20px; }
			h1 { color: #333; }
			.endpoint { background: #f5f5f5; padding: 10px; margin: 10px 0; border-radius: 5px; }
		</style>
	</head>
	<body>
		<h1>🚀 Go Web Server!</h1>
		<p>Salesforce API</p>
		
		<div class="endpoint">
			<strong>GET /api/salesforce/case?caseId=500gK00000JCbtiQAD</strong> - GetCase
		</div>
		
		<div class="endpoint">
			<strong>GET /api/salesforce/query</strong> - Query
		</div>
	</body>
	</html>
	`)
}

