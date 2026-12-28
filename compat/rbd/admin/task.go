package admin

import (
	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

// TaskAdmin manages background RBD tasks.
type TaskAdmin struct{ conn commands.MgrCommander }

// Task returns a handle for managing work queued on the manager.
func (a *RBDAdmin) Task() *TaskAdmin { return &TaskAdmin{conn: a.conn} }

// TaskRefs identifies the action and the affected image.
type TaskRefs struct {
	Action        string `json:"action"`
	PoolName      string `json:"pool_name"`
	PoolNamespace string `json:"pool_namespace"`
	ImageName     string `json:"image_name"`
	ImageID       string `json:"image_id"`
}

// TaskResponse is the manager's snapshot of a task, including retry state.
type TaskResponse struct {
	Sequence      int      `json:"sequence"`
	ID            string   `json:"id"`
	Message       string   `json:"message"`
	Refs          TaskRefs `json:"refs"`
	InProgress    bool     `json:"in_progress"`
	Progress      float64  `json:"progress"`
	RetryAttempts int      `json:"retry_attempts"`
	RetryTime     string   `json:"retry_time"`
	RetryMessage  string   `json:"retry_message"`
}

func (a *TaskAdmin) task(action, field, value string) (TaskResponse, error) {
	args := request("task " + action)
	args[field] = value
	var result TaskResponse
	err := admin.Manager(a.conn, args, &result)
	return result, err
}

// AddFlatten queues flattening of a cloned image.
func (a *TaskAdmin) AddFlatten(img ImageSpec) (TaskResponse, error) {
	return a.task("add flatten", "image_spec", img.spec)
}

// AddRemove queues deletion of the named image.
func (a *TaskAdmin) AddRemove(img ImageSpec) (TaskResponse, error) {
	return a.task("add remove", "image_spec", img.spec)
}

// AddTrashRemove queues permanent removal of a trashed image by image ID.
func (a *TaskAdmin) AddTrashRemove(img ImageSpec) (TaskResponse, error) {
	return a.task("add trash remove", "image_id_spec", img.spec)
}

// List returns tasks known to the manager.
func (a *TaskAdmin) List() ([]TaskResponse, error) {
	var tasks []TaskResponse
	err := admin.Manager(a.conn, request("task list"), &tasks)
	return tasks, err
}

// GetTaskByID requests one task from the manager.
func (a *TaskAdmin) GetTaskByID(id string) (TaskResponse, error) {
	return a.task("list", "task_id", id)
}

// Cancel requests cancellation and returns the manager's response.
func (a *TaskAdmin) Cancel(id string) (TaskResponse, error) { return a.task("cancel", "task_id", id) }
