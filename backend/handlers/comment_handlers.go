//similar logic to post_handlers.go

//the file handles operations related to comments in the forum
// GET /api/comments/:commentID
// GET /api/posts/:postID/comments
// GET /api/comments/:commentID
// POST /api/posts/:postID/comments
// PUT /api/comments/:commentID
// DELETE /api/comments/:commentID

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

// GET /api/comments/:commentID
func (s *Server) GetComment(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify commentID from path
	commentID, err := strconv.Atoi(
		r.PathValue("commentID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid comment ID",
		)
		return
	}

	//creating a Go Comment object to store the database result
	var comment models.Comment

	//read one comment using SELECT from sql
	err = s.DB.QueryRow(`
		SELECT
			c.id,
			c.post_id,
			c.content,
			c.author_id,
			u.username,
			c.created_at
		FROM comments c
		JOIN users u ON u.id = c.author_id
		WHERE c.id = ?
	`, commentID).Scan(
		&comment.ID,
		&comment.PostID,
		&comment.Content,
		&comment.AuthorID,
		&comment.Author,
		&comment.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(
			w,
			http.StatusNotFound,
			"comment not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not load comment",
		)
		return
	}

	//return comment to react
	writeJSON(
		w,
		http.StatusOK,
		comment,
	)
}

// GET /api/posts/:postID/comments
func (s *Server) ListComments(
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

	//read all comments using SELECT from sql
	rows, err := s.DB.Query(`
		SELECT
			c.id,
			c.post_id,
			c.content,
			c.author_id,
			u.username,
			c.created_at
		FROM comments c
		JOIN users u ON u.id = c.author_id
		WHERE c.post_id = ?
		ORDER BY c.created_at
	`, postID)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not load comments",
		)
		return
	}

	defer rows.Close()

	comments := []models.Comment{}

	for rows.Next() {
		var comment models.Comment

		err := rows.Scan(
			&comment.ID,
			&comment.PostID,
			&comment.Content,
			&comment.AuthorID,
			&comment.Author,
			&comment.CreatedAt,
		)

		if err != nil {
			writeError(
				w,
				http.StatusInternalServerError,
				"could not read comment data",
			)
			return
		}

		comments = append(comments, comment)
	}

	//return list of comments to react
	writeJSON(
		w,
		http.StatusOK,
		comments,
	)
}

// POST /api/posts/:postID/comments
func (s *Server) CreateComment(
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

	var input struct {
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

	input.Content = strings.TrimSpace(input.Content)

	if input.Content == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"content is required",
		)
		return
	}

	//check whether post exists
	var postExists int

	err = s.DB.QueryRow(
		"SELECT id FROM posts WHERE id = ?",
		postID,
	).Scan(&postExists)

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

	//sql INSERT statement
	result, err := s.DB.Exec(
		`INSERT INTO comments(
			post_id,
			content,
			author_id
		)
		VALUES(?, ?, ?)`,
		postID,
		input.Content,
		s.currentUserID(r),
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not create comment",
		)
		return
	}

	id, err := result.LastInsertId()

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not get new comment ID",
		)
		return
	}

	//send over data to react
	writeJSON(
		w,
		http.StatusCreated,
		map[string]any{
			"id": id,
			"postId": postID,
			"content": input.Content,
			"authorId": s.currentUserID(r),
		},
	)
}

// PUT /api/comments/:commentID
func (s *Server) UpdateComment(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify commentID from path
	id, err := strconv.Atoi(
		r.PathValue("commentID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid comment ID",
		)
		return
	}

	var input struct {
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

	input.Content = strings.TrimSpace(input.Content)

	if input.Content == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"content is required",
		)
		return
	}

	//find the author of the comment
	var authorID int

	err = s.DB.QueryRow(
		"SELECT author_id FROM comments WHERE id = ?",
		id,
	).Scan(&authorID)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(
			w,
			http.StatusNotFound,
			"comment not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not find comment",
		)
		return
	}

	//check whether current user owns the comment
	if authorID != s.currentUserID(r) {
		writeError(
			w,
			http.StatusForbidden,
			"you may only edit your own comment",
		)
		return
	}

	//UPDATE sql statement
	_, err = s.DB.Exec(
		`UPDATE comments
		 SET content = ?
		 WHERE id = ? AND author_id = ?`,
		input.Content,
		id,
		s.currentUserID(r),
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not update comment",
		)
		return
	}

	//send over data to react
	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"id": id,
			"content": input.Content,
		},
	)
}

// DELETE /api/comments/:commentID
func (s *Server) DeleteComment(
	w http.ResponseWriter,
	r *http.Request,
) {
	//identify commentID from path
	id, err := strconv.Atoi(
		r.PathValue("commentID"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid comment ID",
		)
		return
	}

	//find the author of the comment
	var authorID int

	err = s.DB.QueryRow(
		"SELECT author_id FROM comments WHERE id = ?",
		id,
	).Scan(&authorID)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(
			w,
			http.StatusNotFound,
			"comment not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not find comment",
		)
		return
	}

	//check whether current user owns the comment
	if authorID != s.currentUserID(r) {
		writeError(
			w,
			http.StatusForbidden,
			"you may only delete your own comment",
		)
		return
	}

	//DELETE sql statement
	_, err = s.DB.Exec(
		"DELETE FROM comments WHERE id = ?",
		id,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"could not delete comment",
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}