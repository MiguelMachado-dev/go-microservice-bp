package main

import (
	"fmt"
	"log"
	"net/http"

	"go-microservice/internal/handler"
)

func main() {
	http.HandleFunc("/", handler.HelloHandler)

	http.HandleFunc("/products", handler.ProductsRouter)

	fmt.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
