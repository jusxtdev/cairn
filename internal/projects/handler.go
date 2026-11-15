package projects

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jusxtdev/cairn/internal/httpx"
	"github.com/jusxtdev/cairn/internal/requestctx"
)

type ProjectsHandler struct {
	ProjectRepo *ProjectRepository
}

type ProjectStatus string
const (
	ProjectTodo ProjectStatus="todo"
	ProjectDoing ProjectStatus="doing"
	ProjectDone ProjectStatus="done"
	ProjectArchived ProjectStatus="archive"
)

func NewHandler(db *pgxpool.Pool) *ProjectsHandler {
	return &ProjectsHandler{
		&ProjectRepository{
			Db: db,
		},
	}
}

type CreateProjectRequest struct {
	Title string `json:"title"`
	Description string `json:"description,omitempty"`
	Deadline time.Time `json:"deadline,omitempty"`
	ProjectStatus ProjectStatus `json:"project_status"`
}
func (h *ProjectsHandler)CreateProject(w http.ResponseWriter, r *http.Request) {
	// decode response body and userId
	var body CreateProjectRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&body)
	if err != nil {
		fail(w, ErrBadRequest)
		return
	}
	userId, ok := requestctx.GetUserId(r.Context())
	if !ok {
		fail(w, errors.New("user id missing from request context"))
		return
	}

	// create project
	CreateProjectInput := CreateProjectInput{
		Title:       body.Title,
		Description: body.Description,
		Deadline:    &body.Deadline,
		ProjectStatus: body.ProjectStatus,
		UserId:      userId,
	}
	err = h.ProjectRepo.CreateProject(r.Context(), CreateProjectInput)
	if err != nil {
		fail(w, err)
		return
	}
	httpx.WriteJSONResponse(w, http.StatusCreated, httpx.Response{
		Status: true,
		Message: "project create successfully",
	})
	slog.Info("project created successfully", "title", body.Title, "userId", userId)
}