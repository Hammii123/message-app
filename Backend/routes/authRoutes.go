
package routes

import (
	"net/http"

	"chat-app/controllers"
	"chat-app/middleware"
	chatws "chat-app/websocket"
)

var chatHub = chatws.NewHub()

func AuthRoutes() {
	go chatHub.Run()

	// Authentication
	http.HandleFunc("/api/auth/register", controllers.Register)
	http.HandleFunc("/api/auth/login", controllers.Login)

	http.Handle(
		"/api/auth/me",
		middleware.AuthMiddleware(http.HandlerFunc(controllers.Me)),
	)

	// User Management
	http.Handle(
		"/api/users/me",
		middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				controllers.GetUser(w, r)
			case http.MethodPut:
				controllers.ReplaceUser(w, r)
			case http.MethodPatch:
				controllers.UpdateUser(w, r)
			case http.MethodDelete:
				controllers.DeleteUser(w, r)
			default:
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		})),
	)

	http.Handle(
		"/api/users",
		middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				controllers.GetAllUsers(w, r)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
		})),
	)

	// Message History
	http.Handle(
		"/api/conversations",
		middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				controllers.GetMyConversations(w, r)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
		})),
	)

	http.Handle(
		"/api/messages",
		middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				controllers.GetConversationMessages(w, r)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
		})),
	)

	http.Handle(
    "/api/upload",
    middleware.AuthMiddleware(http.HandlerFunc(controllers.UploadFile)),
)


	// File Download
http.Handle(
    "/api/files/",
    middleware.AuthMiddleware(http.HandlerFunc(controllers.DownloadFile)),
)
	// WebSocket
	http.Handle(
		"/api/ws",
		middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := middleware.GetUserID(r)
			chatws.ServeWs(chatHub, userID, w, r)
		})),
	)
}
