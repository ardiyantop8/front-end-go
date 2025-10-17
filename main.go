package main

import (
	"front-end-go/config"
	"front-end-go/controllers/categorycontroller"
	"front-end-go/controllers/homecontroller"
	"front-end-go/controllers/productcontroller"
	"log"
	"net/http"
)

func main() {
	config.ConnectDB()

	// 1. HomePages
	http.HandleFunc("/", homecontroller.Welcome)

	// 2. CategoriesPages
	http.HandleFunc("/categories", categorycontroller.Index)
	http.HandleFunc("/categories/add", categorycontroller.Add)
	http.HandleFunc("/categories/edit", categorycontroller.Edit)
	http.HandleFunc("/categories/delete", categorycontroller.Delete)

	// 3. ProductsPages
	http.HandleFunc("/products", productcontroller.Index)
	http.HandleFunc("/products/add", productcontroller.Add)
	http.HandleFunc("/products/detail", productcontroller.Detail)
	http.HandleFunc("/products/edit", productcontroller.Edit)
	http.HandleFunc("/products/delete", productcontroller.Delete)

	log.Println("Starting server on port 4090")
	http.ListenAndServe(":4090", nil)
}
