package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Product represents a product with essential attributes.
type Product struct {
	Id       string  `json:"Id"`
	Name     string  `json:"Name"`
	Quantity int     `json:"Quantity"`
	Price    float64 `json:"Price"`
}

// Products holds our in-memory list of products.
var Products []Product

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the HomePage!")
	log.Println("Endpoint Hit: homePage")
}

func returnAllProducts(w http.ResponseWriter, r *http.Request) {
	log.Println("Endpoint hit: returnAllProducts")
	json.NewEncoder(w).Encode(Products)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	log.Println(r.URL.Path)
	// Extract the product ID from URL (e.g., /products/1)
	key := r.URL.Path[len("/products/"):]
	for _, product := range Products {
		// Directly compare string IDs.
		if product.Id == key {
			json.NewEncoder(w).Encode(product)
			return
		}
	}
}

func handleRequests() {
	http.HandleFunc("/products", returnAllProducts)
	http.HandleFunc("/products/", getProduct)
	http.HandleFunc("/", homePage)
	http.ListenAndServe("localhost:3000", nil)
}

func main() {
	Products = []Product{
		{Id: "1", Name: "Chair", Quantity: 100, Price: 100.00},
		{Id: "2", Name: "Desk", Quantity: 200, Price: 200.00},
	}
	handleRequests()
}
