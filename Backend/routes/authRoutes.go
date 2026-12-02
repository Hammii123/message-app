
package routes

import (
	"net/http"

	"chat-app/controllers"
	"chat-app/middleware"
	chatws "chat-app/websocket"
)

var chatHub = chatws.NewHub()

func AuthRoutes() {

	// Start WebSocket Hub
	go chatHub.Run()

	// Authentication routes
	http.HandleFunc("/api/auth/register", controllers.Register)
	http.HandleFunc("/api/auth/login", controllers.Login)

	// Protected profile route
	http.Handle(
		"/api/auth/me",
		middleware.AuthMiddleware(
			http.HandlerFunc(controllers.Me),
		),
	)

	// Protected WebSocket route
	http.Handle(
		"/api/ws",
		middleware.AuthMiddleware(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

				userID := middleware.GetUserID(r)

				chatws.ServeWs(chatHub, userID, w, r)
			}),
		),
	)
}
