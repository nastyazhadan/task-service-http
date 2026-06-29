package mysql

import (
	"context"
	"database/sql"

	"github.com/nastyazhadan/task-service/internal/domain/models"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) TeamSummary(ctx context.Context) ([]models.TeamSummary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			t.id AS team_id,
			t.name AS team_name,
			COUNT(DISTINCT tm.user_id) AS members_count,
			COUNT(DISTINCT CASE
				WHEN task.status = 'done' AND task.done_at >= UTC_TIMESTAMP() - INTERVAL 7 DAY THEN task.id
			END) AS done_last_7_days
		FROM teams t
		JOIN users creator ON creator.id = t.created_by
		LEFT JOIN team_members tm ON tm.team_id = t.id
		LEFT JOIN tasks task ON task.team_id = t.id
		GROUP BY t.id, t.name
		ORDER BY t.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.TeamSummary, 0)
	for rows.Next() {
		var item models.TeamSummary
		if err = rows.Scan(&item.TeamID, &item.TeamName, &item.MembersCount, &item.DoneLast7Days); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *ReportRepository) TopTaskCreatorsByTeam(ctx context.Context) ([]models.TopTaskCreator, error) {
	rows, err := r.db.QueryContext(ctx, `
		WITH ranked AS (
			SELECT
				t.team_id,
				team.name AS team_name,
				t.created_by AS user_id,
				u.name AS user_name,
				u.email AS user_email,
				COUNT(*) AS created_count,
				ROW_NUMBER() OVER (
					PARTITION BY t.team_id
					ORDER BY COUNT(*) DESC, t.created_by ASC
				) AS rn
			FROM tasks t
			JOIN teams team ON team.id = t.team_id
			JOIN users u ON u.id = t.created_by
			WHERE t.created_at >= UTC_TIMESTAMP() - INTERVAL 1 MONTH
			GROUP BY t.team_id, team.name, t.created_by, u.name, u.email
		)
		SELECT team_id, team_name, user_id, user_name, user_email, created_count, rn
		FROM ranked
		WHERE rn <= 3
		ORDER BY team_name ASC, rn ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.TopTaskCreator, 0)
	for rows.Next() {
		var item models.TopTaskCreator
		if err = rows.Scan(&item.TeamID, &item.TeamName, &item.UserID, &item.UserName, &item.UserEmail, &item.CreatedCount, &item.Rank); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *ReportRepository) FindTasksWithInvalidAssignees(ctx context.Context) ([]models.InvalidTaskAssignee, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			t.id AS task_id,
			t.title,
			t.team_id,
			team.name AS team_name,
			t.assignee_id,
			u.email AS assignee_email
		FROM tasks t
		JOIN teams team ON team.id = t.team_id
		JOIN users u ON u.id = t.assignee_id
		LEFT JOIN team_members tm
			ON tm.team_id = t.team_id
			AND tm.user_id = t.assignee_id
		WHERE t.assignee_id IS NOT NULL
		  AND tm.user_id IS NULL
		ORDER BY t.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.InvalidTaskAssignee, 0)
	for rows.Next() {
		var item models.InvalidTaskAssignee
		if err = rows.Scan(&item.TaskID, &item.Title, &item.TeamID, &item.TeamName, &item.AssigneeID, &item.AssigneeEmail); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
