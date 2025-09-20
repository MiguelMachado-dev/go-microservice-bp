package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Product struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type SuccessResponse struct {
	Status  string  `json:"status"`
	Message string  `json:"message"`
	Product Product `json:"product"`
}

func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var p Product
	fmt.Println("Request received...")

	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	response := SuccessResponse{
		Status:  "success",
		Message: "Product created successfully",
		Product: p,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(response)
}

func ProductsRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		CreateProductHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
