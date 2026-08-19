package api

import (
	"net/http"
	"time"

	"github.com/88x8gysph5-hue/goFinalSprint/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	var tasks []*db.Task
	var err error
	search := r.FormValue("search")
	if search != "" {
		if _, err = time.Parse(db.TimeSearchFormat, search); err == nil {
			tasks, err = db.TasksDataSearch(search, 50)
		} else {
			tasks, err = db.TasksSearch(search, 50)
		}
	} else {
		tasks, err = db.Tasks(50)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
