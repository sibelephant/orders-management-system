package main

import "net/http"

type handler struct {
	//gateway
}

func NewHandler() *handler {
	return &handler{}
}

func (h * handler) registerRoutes(mux *http.ServeMux){
	mux.HandleFunc("POST /api/cutomers/{customerID}/orders",h.HandleCreateOrder)
}

func (h * handler) HandleCreateOrder(w http.ResponseWriter, r *http.Request){
	w.WriteHeader(http.StatusCreated)
}