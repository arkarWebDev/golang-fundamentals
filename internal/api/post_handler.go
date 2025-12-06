package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type PostHandler struct {}

func NewPostHandler () *PostHandler {
	return  &PostHandler{}
}

func (ph *PostHandler)HandleGetPostById(w http.ResponseWriter,r *http.Request){
	paramsPostId := chi.URLParam(r,"id")
	if paramsPostId == "" {
		http.NotFound(w,r)
		return
	}

	postId, err:=strconv.ParseInt(paramsPostId,10,64)
if err != nil {
	http.NotFound(w,r)
	return
}
fmt.Fprintf(w,"This is post id %d\n",postId)
}

func (ph *PostHandler)HandleCreatePost(w http.ResponseWriter,r *http.Request){
	fmt.Fprintln(w,"New post created.")
}