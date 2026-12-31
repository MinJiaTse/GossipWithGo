package main

import (
	"net/http"

	"backend/handlers"
	"log"
	"github.com/joho/godotenv"
)

//CORS middleware
//runs before the routes
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//allows react frontend to make requests from: http://localhost:5173
		w.Header().Set(
			"Access-Control-Allow-Origin",
			"http://localhost:5173",
		)

		//allows react to send JSON for Content-Type and JWTs for authorisation
		w.Header().Set(
			"Access-Control-Allow-Headers",
			"Content-Type, Authorization",
		)

		//allow these API options
		w.Header().Set(
			"Access-Control-Allow-Methods",
			"GET, POST, PUT, DELETE, OPTIONS",
		)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	//loading .env file for secrets
	if err := godotenv.Load(); err != nil {
        log.Fatal("Error loading .env file")
    }

	db := openDatabase()
	defer db.Close()

	server := handlers.NewServer(db)

	//all routing done below:
	mux := http.NewServeMux() //router created

	//AUTHENTICATION ROUTES
	//register
	mux.HandleFunc(
		"POST /api/auth/register",
		server.Register,
	)

	//log in
	mux.HandleFunc(
		"POST /api/auth/login",
		server.Login,
	)

	//TOPIC ROUTES
	//get one topic
	mux.HandleFunc(
		"GET /api/topics/{topicID}",
		server.GetTopic,
	)

	//get all topics
	mux.HandleFunc(
		"GET /api/topics",
		server.ListTopics,
	)

	//create a topic (need auth)
	mux.Handle(
		"POST /api/topics",
		server.RequireAuth(
			http.HandlerFunc(server.CreateTopic),
		),
	)

	//update a topic (need auth)
	mux.Handle(
		"PUT /api/topics/{topicID}",
		server.RequireAuth(
			http.HandlerFunc(server.UpdateTopic),
		),
	)

	//delete a topic (need auth)
	mux.Handle(
		"DELETE /api/topics/{topicID}",
		server.RequireAuth(
			http.HandlerFunc(server.DeleteTopic),
		),
	)

	//POSTS ROUTES
	//get one post
	mux.HandleFunc(
		"GET /api/posts/{postID}",
		server.GetPost,
	)
	//get all posts
	mux.HandleFunc(
		"GET /api/topics/{topicID}/posts",
		server.ListPosts,
	)
	//create a post (need auth)
	mux.Handle(
		"POST /api/topics/{topicID}/posts",
		server.RequireAuth(
			http.HandlerFunc(server.CreatePost),
		),
	)

	//update a post (need auth)
	mux.Handle(
		"PUT /api/posts/{postID}",
		server.RequireAuth(
			http.HandlerFunc(server.UpdatePost),
		),
	)

	//delete a post (need auth)
	mux.Handle(
		"DELETE /api/posts/{postID}",
		server.RequireAuth(
			http.HandlerFunc(server.DeletePost),
		),
	)

	//COMMENTS ROUTES
	//get one comment
	mux.HandleFunc(
		"GET /api/comments/{commentID}",
		server.GetComment,
	)

	//get all comments
	mux.HandleFunc(
		"GET /api/posts/{postID}/comments",
		server.ListComments,
	)

	//create a comment
	mux.Handle(
		"POST /api/posts/{postID}/comments",
		server.RequireAuth(
			http.HandlerFunc(server.CreateComment),
		),
	)

	//update a comment (need auth)
	mux.Handle(
		"PUT /api/comments/{commentID}",
		server.RequireAuth(
			http.HandlerFunc(server.UpdateComment),
		),
	)

	//delete a comment (need auth)
	mux.Handle(
		"DELETE /api/comments/{commentID}",
		server.RequireAuth(
			http.HandlerFunc(server.DeleteComment),
		),
	)

	//backend running successful
	println("Backend running at http://localhost:8080")

	if err := http.ListenAndServe(
		":8080",
		cors(mux),
	); err != nil {
		panic(err)
	}
}