package http

import (
	"RestAPIHW/todo"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *todo.List
}

func NewHTTPHandlers(todoList *todo.List) *HTTPHandlers {
	return &HTTPHandlers{
		todoList: todoList,
	}
}

func (h *HTTPHandlers) handleAddBook(w http.ResponseWriter, r *http.Request) {
	var bookDTO BookDTO
	if err := json.NewDecoder(r.Body).Decode(&bookDTO); err != nil {
		errDTO := NewErrDTO(err)

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return

	}
	if err := bookDTO.ValidateForCreate(); err != nil {
		errDTO := NewErrDTO(err)

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	todoBook := todo.NewBook(bookDTO.Title, bookDTO.Author, bookDTO.Pages)
	if err := h.todoList.AddBook(todoBook); err != nil {
		errDTO := NewErrDTO(err)
		CheckErr(err, errDTO, w)

		return
	}

	b, err := json.MarshalIndent(todoBook, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response", err)
		return
	}

}

func (h *HTTPHandlers) handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	if err := h.todoList.DeleteBook(title); err != nil {
		errDTO := NewErrDTO(err)
		CheckErr(err, errDTO, w)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (h *HTTPHandlers) handleCompleteBook(w http.ResponseWriter, r *http.Request) {
	var completeDTO CompleteBookDTO
	if err := json.NewDecoder(r.Body).Decode(&completeDTO); err != nil {
		errDTO := NewErrDTO(err)

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]

	if completeDTO.Complete {
		if _, err := h.todoList.CompleteBook(title); err != nil {
			errDTO := NewErrDTO(err)
			CheckErr(err, errDTO, w)

			return
		}
	} else {
		if err := h.todoList.UnCompleteBook(title); err != nil {
			errDTO := NewErrDTO(err)
			CheckErr(err, errDTO, w)

			return
		}
	}

}

func (h *HTTPHandlers) handleGetBook(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	book, err := h.todoList.GetBook(title)
	if err != nil {
		errDTO := NewErrDTO(err)
		CheckErr(err, errDTO, w)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response", err)
		return
	}
}

func (h *HTTPHandlers) handleListBooks(w http.ResponseWriter, r *http.Request) {
	books := h.todoList.ListBooks()
	b, err := json.MarshalIndent(books, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response", err)
		return
	}
}

func (h *HTTPHandlers) handleListCompletedOrUncompletedBooks(w http.ResponseWriter, r *http.Request) {
	completedStr := r.URL.Query().Get("completed")

	completed, err := strconv.ParseBool(completedStr)
	if err != nil {
		http.Error(w, "invalid completed parameter", http.StatusBadRequest)
		return
	}

	completedOrUncompletedBooks := h.todoList.ListCompletedOrUncompletedBooks(completed)
	b, err := json.MarshalIndent(completedOrUncompletedBooks, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response", err)
		return
	}
}
