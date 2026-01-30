package http

import "github.com/gorilla/mux"

func newRouter(h *HTTPHandler) *mux.Router {
	r := mux.NewRouter()

	// CRUDL
	r.HandleFunc("/subscriptions", h.CreateSubscription).Methods("POST")
	r.HandleFunc("/subscriptions", h.ListSubscriptions).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", h.GetSubscription).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", h.UpdateSubscription).Methods("PUT")
	r.HandleFunc("/subscriptions/{id}", h.DeleteSubscription).Methods("DELETE")

	// aggregation
	r.HandleFunc("/subscriptions/total", h.GetTotalPrice).Methods("GET")

	return r
}
