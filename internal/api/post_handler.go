package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/arkarwebdev/go-fundamentals/internal/store"
	"github.com/go-chi/chi/v5"
)

type PostHandler struct {
	postStore store.PostStore
}

func NewPostHandler(ps store.PostStore) *PostHandler {
	return &PostHandler{
		postStore: ps,
	}
}

func (ph *PostHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	var post store.Post

	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, "Invaild request data", http.StatusBadRequest)
		return
	}

	createdPost, err := ph.postStore.CreatePost(&post)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Can't create post", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdPost)
}

func (ph *PostHandler) HandleGetPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := ph.postStore.GetPosts()

	if err != nil {
		fmt.Println(err)
		http.Error(w, "Can't get posts right now", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(posts)
}

func (ph *PostHandler) HandleGetPostById(w http.ResponseWriter, r *http.Request) {
	paramsPostId := chi.URLParam(r, "id")
	if paramsPostId == "" {
		http.NotFound(w, r)
		return
	}

	postId, err := strconv.ParseInt(paramsPostId, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	post, err := ph.postStore.GetPostById(postId)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Can't get post right now", http.StatusNotFound)
		return
	}

	if post == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

func (ph *PostHandler) HandleUpdatePost(w http.ResponseWriter, r *http.Request) {
	paramsPostId := chi.URLParam(r, "id")
	if paramsPostId == "" {
		http.NotFound(w, r)
		return
	}

	postId, err := strconv.ParseInt(paramsPostId, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return

	}

	var post store.Post
	err = json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		http.Error(w, "Invaild request data", http.StatusBadRequest)
		return
	}

	post.ID = postId

	updatedPost, err := ph.postStore.UpdatePost(&post)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Can't update post right now", http.StatusInternalServerError)
		return
	}

	if updatedPost == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updatedPost)
}

func (ph *PostHandler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {
	paramsPostId := chi.URLParam(r, "id")
	if paramsPostId == "" {
		http.NotFound(w, r)
		return
	}

	postId, err := strconv.ParseInt(paramsPostId, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return

	}

	err = ph.postStore.DeletePost(postId)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Can't delete post right now", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
