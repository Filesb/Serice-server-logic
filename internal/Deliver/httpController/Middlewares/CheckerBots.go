package Middlewares

import (
	"Kaban/internal/Deliver/httpController"
	"net/http"
	"strings"
)

type Answer struct {
	StatusOperation string `json:"StatusOperation"`
	Error           string `json:"Error"`
	UrlToRedict     string `json:"UrlRedict"`
}

func CheckBots(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		UserAgent := r.Header.Get("User-Agent")
		if strings.Contains(UserAgent, "Bot") {
			httpController.SetAnswer(httpController.InputAnswerData{
				W:    w,
				Code: 0,
				Data: Answer{
					StatusOperation: httpController.Break,
					Error:           "Bots aren't allowed",
				},
			})
		}
		next.ServeHTTP(w, r)
	})
}
