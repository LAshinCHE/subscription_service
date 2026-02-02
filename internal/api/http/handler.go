package http

import "subscription_service/internal/service"

type HTTPHandler struct {
	subscription service.SubscriptionI
}

func NewHandler(sub service.SubscriptionI) *HTTPHandler {
	return &HTTPHandler{
		subscription: sub,
	}
}
