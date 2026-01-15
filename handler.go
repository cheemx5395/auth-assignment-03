package main

import (
	"encoding/json"
	"net/http"
)

type AccessRequest struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	DocID    int    `json:"doc_id"`
}

type AccessResponse struct {
	Message string `json:"message"`
	Content string `json:"content,omitempty"`
}

func accessDocumentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user := User{
		Username: req.Username,
		Role:     req.Role,
	}

	doc, found := findDocumentByID(req.DocID)
	if !found {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(AccessResponse{
			Message: "Document not found",
		})
		return
	}

	if canAccess(user, doc) {
		json.NewEncoder(w).Encode(AccessResponse{
			Message: "Access Granted",
			Content: doc.Content,
		})
		return
	}

	w.WriteHeader(http.StatusForbidden)
	json.NewEncoder(w).Encode(AccessResponse{
		Message: "Access Denied",
	})
}
