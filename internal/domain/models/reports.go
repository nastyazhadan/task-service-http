package models

import "github.com/google/uuid"

type TeamSummary struct {
	TeamID        uuid.UUID `json:"team_id"`
	TeamName      string    `json:"team_name"`
	MembersCount  int64     `json:"members_count"`
	DoneLast7Days int64     `json:"done_last_7_days"`
}

type TopTaskCreator struct {
	TeamID       uuid.UUID `json:"team_id"`
	TeamName     string    `json:"team_name"`
	UserID       uuid.UUID `json:"user_id"`
	UserName     string    `json:"user_name"`
	UserEmail    string    `json:"user_email"`
	CreatedCount int64     `json:"created_count"`
	Rank         int64     `json:"rank"`
}

type InvalidTaskAssignee struct {
	TaskID        uuid.UUID `json:"task_id"`
	Title         string    `json:"title"`
	TeamID        uuid.UUID `json:"team_id"`
	TeamName      string    `json:"team_name"`
	AssigneeID    uuid.UUID `json:"assignee_id"`
	AssigneeEmail string    `json:"assignee_email"`
}
