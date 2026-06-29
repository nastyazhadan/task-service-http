package tests

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	mysqlcontainer "github.com/testcontainers/testcontainers-go/modules/mysql"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/nastyazhadan/task-service/internal/domain/models"
	"github.com/nastyazhadan/task-service/internal/infrastructure/mysql"
)

func TestTaskRepositoryIntegration_CreateListHistory(t *testing.T) {
	ctx := context.Background()

	container, err := mysqlcontainer.Run(ctx,
		"mysql:8.4",
		mysqlcontainer.WithDatabase("task_service"),
		mysqlcontainer.WithUsername("task_user"),
		mysqlcontainer.WithPassword("task_password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("ready for connections").WithStartupTimeout(2*time.Minute),
		),
	)
	if err != nil {
		t.Fatalf("start mysql container: %v", err)
	}
	defer func() { _ = container.Terminate(ctx) }()

	dsn, err := container.ConnectionString(ctx, "parseTime=true", "multiStatements=true")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err = pingDB(ctx, db); err != nil {
		t.Fatalf("ping db: %v", err)
	}

	if err = applyMigrations(ctx, db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	userRepo := mysql.NewUserRepository(db)
	teamRepo := mysql.NewTeamRepository(db)
	taskRepo := mysql.NewTaskRepository(db)

	creator, err := userRepo.Create(ctx, models.User{
		ID:           uuid.New(),
		Email:        "creator@example.com",
		Name:         "Creator",
		PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	team, err := teamRepo.Create(ctx, models.Team{
		ID:        uuid.New(),
		Name:      "Core",
		CreatedBy: creator.ID,
	})
	if err != nil {
		t.Fatalf("create team: %v", err)
	}

	if err = teamRepo.AddMember(ctx, models.TeamMember{
		TeamID: team.ID,
		UserID: creator.ID,
		Role:   models.TeamRoleOwner,
	}); err != nil {
		t.Fatalf("add member: %v", err)
	}

	task, err := taskRepo.Create(ctx, models.Task{
		ID:        uuid.New(),
		TeamID:    team.ID,
		Title:     "Integration task",
		Status:    models.TaskStatusTodo,
		CreatedBy: creator.ID,
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	items, err := taskRepo.List(ctx, models.TaskFilter{
		TeamID: team.ID,
		Limit:  20,
		Offset: 0,
	})
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(items) != 1 || items[0].ID != task.ID {
		t.Fatalf("unexpected list result: %+v", items)
	}

	newTitle := "Updated task"
	updated, err := taskRepo.Update(ctx, task.ID, models.TaskPatch{Title: &newTitle})
	if err != nil {
		t.Fatalf("update task: %v", err)
	}
	if updated.Title != newTitle {
		t.Fatalf("title was not updated: %+v", updated)
	}

	value := "updated"
	if err = taskRepo.AddHistory(ctx, []models.TaskHistory{
		{
			ID:        uuid.New(),
			TaskID:    task.ID,
			ChangedBy: creator.ID,
			FieldName: "title",
			NewValue:  &value,
		},
	}); err != nil {
		t.Fatalf("add history: %v", err)
	}

	history, err := taskRepo.History(ctx, task.ID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 1 || history[0].FieldName != "title" {
		t.Fatalf("unexpected history: %+v", history)
	}
}

func applyMigrations(ctx context.Context, db *sql.DB) error {
	root := filepath.Join("..", "migrations")

	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}

	files := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".up.sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	for _, file := range files {
		data, readError := os.ReadFile(filepath.Join(root, file))
		if readError != nil {
			return readError
		}
		if _, err = db.ExecContext(ctx, string(data)); err != nil {
			return err
		}
	}

	return nil
}

func pingDB(ctx context.Context, db *sql.DB) error {
	deadline := time.Now().Add(60 * time.Second)

	for {
		err := db.PingContext(ctx)
		if err == nil {
			return nil
		}

		if time.Now().After(deadline) {
			return err
		}

		time.Sleep(1 * time.Second)
	}
}
