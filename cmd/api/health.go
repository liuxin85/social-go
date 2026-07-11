package main

import (
	"net/http"
	"social/internal/store"
)

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))

	app.store.Posts.Create(r.Context(), &store.Post{})

}
