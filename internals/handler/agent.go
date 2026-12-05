package handler

// import (
// 	"encoding/json"
// 	"net/http"
// )

// func (h *Handler) AskAgent(w http.ResponseWriter, r *http.Request) {
// 	var req struct {
// 		Repository string `json:"repository"`
// 		Message    string `json:"message"`
// 	}

// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "invalid request", http.StatusBadRequest)
// 		return
// 	}

// 	if req.Repository == "" || req.Message == "" {
// 		http.Error(w, "repository and message are required", http.StatusBadRequest)
// 		return
// 	}

// 	// Resolve and authorize the repository here.
// 	// Never trust an arbitrary filesystem path from the client.

// 	answer, err := h.Agent.Run(r.Context(), req.Message)
// 	if err != nil {
// 		http.Error(w, "agent execution failed", http.StatusInternalServerError)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")

// 	json.NewEncoder(w).Encode(map[string]any{
// 		"status": "completed",
// 		"answer": answer,
// 	})
// }
