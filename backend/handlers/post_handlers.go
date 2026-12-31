//similar logic to topic_handlers.go

//the file handles operations related to posts in the forum
// GET /api/posts/:postID (retrieve a single post)
// GET /api/topics/:topicID/posts
// GET /api/posts/:postID
// POST /api/topics/:topicID/posts
// PUT /api/posts/:postID
// DELETE /api/posts/:postID
package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"backend/models"
)

// GET /api/posts/:postID (retrieve a single post)
func (s *Server) GetPost(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify postID from path
	postID, err := strconv.Atoi(
		r.PathValue("postID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid post ID",
		)
		return
	}

	//creating a Go Post object to store the database result
	var post models.Post

	//read one post using SELECT from sql
	err = s.DB.QueryRow(`
		SELECT
			p.id,
			p.topic_id,
			p.title,
			p.content,
			p.author_id,
			u.username,
			p.created_at
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.id = ?`,
		postID,
	).Scan(
		&post.ID,
		&post.TopicID,
		&post.Title,
		&post.Content,
		&post.AuthorID,
		&post.Author,
		&post.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(
			w,
			http.StatusNotFound,
			"post not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not load post",
		)
		return
	}

	//return post to react
	writeJSON(
		w,
		http.StatusOK,
		post,
	)
}

// GET /api/topics/:topicID/posts
func (s *Server) ListPosts(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify topicID from path
	topicID, err := strconv.Atoi(
		r.PathValue("topicID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid topic ID",
		)
		return
	}

	//read all rows using SELECT from sql
	rows, err := s.DB.Query(`
		SELECT
			p.id,
			p.topic_id,
			p.title,
			p.content,
			p.author_id,
			u.username,
			p.created_at
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.topic_id = ?
		ORDER BY p.created_at DESC`,
		topicID,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not load posts",
		)
		return
	}

	defer rows.Close()

	posts := []models.Post{}

	for rows.Next() {
		var post models.Post

		err := rows.Scan(
			&post.ID,
			&post.TopicID,
			&post.Title,
			&post.Content,
			&post.AuthorID,
			&post.Author,
			&post.CreatedAt,
		)

		if err != nil {
			writeError(
				w,
				http.StatusInternalServerError,
				"could not read post data",
			)
			return
		}

		posts = append(posts, post)
	}

	//return list of posts to react
	writeJSON(
		w,
		http.StatusOK,
		posts,
	)
}


// POST /api/topics/:topicID/posts
func (s *Server) CreatePost(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify topicID from path
	topicID, err := strconv.Atoi(
		r.PathValue("topicID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid topic ID",
		)
		return
	}

	var input struct {
		Title string `json:"title"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid JSON",
		)
		return
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" || input.Content == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"title and content are required",
		)
		return
	}

	//check whether topic exists
	var topicExists int

	err = s.DB.QueryRow(
		"SELECT id FROM topics WHERE id = ?",
		topicID,
	).Scan(&topicExists)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(
			w,
			http.StatusNotFound,
			"topic not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not find topic",
		)
		return
	}

	//sql INSERT statement
	result, err := s.DB.Exec(
		`INSERT INTO posts(
			topic_id,
			title,
			content,
			author_id
		)
		VALUES(?, ?, ?, ?)`,
		topicID,
		input.Title,
		input.Content,
		s.currentUserID(r),
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not create post",
		)
		return
	}
	

	//send over data to react
	id, err := result.LastInsertId()

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not get new post ID",
		)
		return
	}

	//get the complete post including the author's username
	var post models.Post

	err = s.DB.QueryRow(`
		SELECT
			p.id,
			p.topic_id,
			p.title,
			p.content,
			p.author_id,
			u.username,
			p.created_at
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.id = ?
	`, id).Scan(
			&post.ID,
			&post.TopicID,
			&post.Title,
			&post.Content,
			&post.AuthorID,
			&post.Author,
			&post.CreatedAt,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not load created post",
		)
		return
	}

	//send over the complete post data to react
	writeJSON(
		w,
		http.StatusCreated,
		post,
	)
}

// PUT /api/posts/:postID
func (s *Server) UpdatePost(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify postID from path
	id, err := strconv.Atoi(
		r.PathValue("postID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid post ID",
		)
		return
	}

	var input struct {
		Title string `json:"title"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid JSON",
		)
		return
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" || input.Content == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"title and content are required",
		)
		return
	}

	//find the author of the post
	var authorID int

	err = s.DB.QueryRow(
		"SELECT author_id FROM posts WHERE id = ?",
		id,
	).Scan(&authorID)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(
			w,
			http.StatusNotFound,
			"post not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not find post",
		)
		return
	}

	//check whether current user owns the post
	if authorID != s.currentUserID(r) {
		writeError(
			w,
			http.StatusForbidden,
			"you may only edit your own post",
		)
		return
	}

	//UPDATE sql statement
	_, err = s.DB.Exec(
		`UPDATE posts
		 SET title = ?, content = ?
		 WHERE id = ? AND author_id = ?`,
		input.Title,
		input.Content,
		id,
		s.currentUserID(r),
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not update post",
		)
		return
	}

	//send over data to react
	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"id": id,
			"title": input.Title,
			"content": input.Content,
		},
	)
}

// DELETE /api/posts/:postID
func (s *Server) DeletePost(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify postID from path
	id, err := strconv.Atoi(
		r.PathValue("postID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid post ID",
		)
		return
	}

	//find the author of the post
	var authorID int

	err = s.DB.QueryRow(
		"SELECT author_id FROM posts WHERE id = ?",
		id,
	).Scan(&authorID)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(
			w,
			http.StatusNotFound,
			"post not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not find post",
		)
		return
	}

	//check whether current user owns the post
	if authorID != s.currentUserID(r) {
		writeError(
			w,
			http.StatusForbidden,
			"you may only delete your own post",
		)
		return
	}

	//DELETE sql statement
	_, err = s.DB.Exec(
		"DELETE FROM posts WHERE id = ?",
		id,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not delete post",
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}