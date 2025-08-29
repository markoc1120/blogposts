package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/markoc1120/blogposts"
	"github.com/markoc1120/blogposts/blogrenderer"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := blogposts.NewPostsFromFS(os.DirFS("posts"))
	if err != nil {
		http.Error(w, "could not load posts", http.StatusInternalServerError)
	}

	postRenderer, err := blogrenderer.NewPostRenderer()
	if err != nil {
		http.Error(w, "could not create renderer", http.StatusInternalServerError)
		return
	}

	if err = postRenderer.RenderIndex(w, posts); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func PostHandler(w http.ResponseWriter, r *http.Request) {
	endpoint := strings.TrimPrefix(r.URL.Path, "/post/")

	posts, err := blogposts.NewPostsFromFS(os.DirFS("posts"))
	if err != nil {
		http.Error(w, "could not load posts", http.StatusInternalServerError)
	}

	var post blogposts.Post
	found := false
	for _, p := range posts {
		if p.SanitisedTitle() == endpoint {
			post = p
			found = true
			break
		}
	}

	if !found {
		http.NotFound(w, r)
		return
	}

	postRenderer, err := blogrenderer.NewPostRenderer()
	if err != nil {
		http.Error(w, "could not create renderer", http.StatusInternalServerError)
		return
	}

	if err = postRenderer.Render(w, post); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", IndexHandler)
	mux.HandleFunc("/post/", PostHandler)
	log.Fatal(http.ListenAndServe(":5001", mux))
}
