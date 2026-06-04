package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"rest-api/todo"
	"strconv"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *todo.List
}

func NewHTTPHandlers(list *todo.List) *HTTPHandlers {
	return &HTTPHandlers{
		todoList: list,
	}
}

func (h *HTTPHandlers) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	taskTDO := TaskDTO{}

	if err := json.NewDecoder(r.Body).Decode(&taskTDO); err != nil {
		errDTO := NewErrorDTO(err)
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := taskTDO.ValidateCreate(); err != nil {
		errDTO := NewErrorDTO(err)
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	todoTask := todo.NewTask(taskTDO.Title, taskTDO.Description)
	if err := h.todoList.AddTask(todoTask); err != nil {
		errDTO := NewErrorDTO(err)

		if errors.Is(err, todo.ErrorTaskAlreadyExists) {
			http.Error(w, errDTO.ToString(), http.StatusConflict)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	b, err := json.MarshalIndent(todoTask, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err = w.Write(b); err != nil {
		fmt.Println(ErrorFailedToWriteResponse, err)
	}
}

func (h *HTTPHandlers) HandleGetTask(w http.ResponseWriter, r *http.Request) {
	idRaw, _ := mux.Vars(r)["id"]
	//не нужно тк id точно есть
	//if !ok {
	//	errDTO := ErrorDTO{
	//		Message: "Missing id parameter",
	//		Time:    time.Now(),
	//	}
	//	http.Error(w, errDTO.ToString(), http.StatusBadRequest)
	//	return
	//}

	id, err := strconv.Atoi(idRaw)
	if err != nil {
		errDTO := NewErrorDTO(err)
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	task, err := h.todoList.GetTask(int64(id))
	if err != nil {
		errDTO := NewErrorDTO(err)
		if errors.Is(err, todo.ErrorTaskNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	b, err := json.MarshalIndent(task, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	_, err = w.Write(b)
	if err != nil {
		fmt.Println(ErrorFailedToWriteResponse, err)
	}
}

func (h *HTTPHandlers) HandleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	m := h.todoList.ListTasks()

	b, err := json.MarshalIndent(m, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	_, err = w.Write(b)
	if err != nil {
		fmt.Println(ErrorFailedToWriteResponse, err)
	}
}

func (h *HTTPHandlers) HandleGetAllUncompleted(w http.ResponseWriter, r *http.Request) {

}

func (h *HTTPHandlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request) {

}

func (h *HTTPHandlers) HandleUpdateTask(w http.ResponseWriter, r *http.Request) {

}

func (h *HTTPHandlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {

}
