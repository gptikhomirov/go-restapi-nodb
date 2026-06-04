package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"rest-api/todo"
	"strconv"

	"github.com/gorilla/mux"
)

type Handlers struct {
	todoList *todo.List
}

func NewHandlers(list *todo.List) *Handlers {
	return &Handlers{
		todoList: list,
	}
}

func (h *Handlers) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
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

func (h *Handlers) HandleGetTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		errDTO := NewErrorDTO(err)
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	task, err := h.todoList.GetTask(id)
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

func (h *Handlers) HandleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	m := h.todoList.ListTasks()

	b, err := json.MarshalIndent(m, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(b); err != nil {
		fmt.Println(ErrorFailedToWriteResponse, err)
	}
}

func (h *Handlers) HandleGetAllUncompleted(w http.ResponseWriter, r *http.Request) {
	uncompletedTasks := h.todoList.ListUncompletedTasks()

	b, err := json.MarshalIndent(uncompletedTasks, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(b); err != nil {
		fmt.Println(ErrorFailedToWriteResponse, err)
	}
}

func (h *Handlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request) {
	taskCompleteDTO := TaskCompleteDTO{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // не пропустит если "c" написать кириллицей и упадет
	if err := decoder.Decode(&taskCompleteDTO); err != nil {
		errDTO := NewErrorDTO(err)
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	log.Println(taskCompleteDTO)

	id, err := getID(r)
	if err != nil {
		errDTO := NewErrorDTO(err)
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	task, err := h.todoList.CompleteTask(id, taskCompleteDTO.Completed)
	if err != nil {
		errDTO := NewErrorDTO(err)

		if errors.Is(err, todo.ErrorTaskNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	response := TaskCompleteResponseDTO{
		TaskDTO: TaskDTO{
			Title:       task.Title,
			Description: task.Description,
		},
		TaskCompleteDTO: taskCompleteDTO,
	}
	b, err := json.MarshalIndent(response, "", "   ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(b); err != nil {
		fmt.Println(ErrorFailedToWriteResponse, err)
	}
}

func (h *Handlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		errDTO := NewErrorDTO(err)
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := h.todoList.DeleteTask(id); err != nil {
		errDTO := NewErrorDTO(err)
		if errors.Is(err, todo.ErrorTaskNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)

		}
		return
	}

	response := TaskDeleteResponseDTO{ID: id}
	b, err := json.MarshalIndent(response, "", "    ")

	w.WriteHeader(http.StatusOK)
	if _, err = w.Write(b); err != nil {
		fmt.Println(ErrorFailedToWriteResponse, err)
	}
}

func getID(r *http.Request) (int64, error) {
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
		return 0, err
	}

	return int64(id), nil
}
