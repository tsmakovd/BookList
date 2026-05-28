package http

import (
	"RestAPIHW/todo"
	"errors"
	"net/http"
)

func CheckErr(err error, errDTO ErrorDTO, w http.ResponseWriter) {
	if errors.Is(err, todo.ErrBookAlreadyExists) {
		http.Error(w, errDTO.ToString(), http.StatusConflict)
	} else {
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
	}
}
