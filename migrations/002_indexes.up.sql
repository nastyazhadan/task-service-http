CREATE INDEX idx_teams_created_by ON teams(created_by);

CREATE INDEX idx_team_members_user ON team_members(user_id);
CREATE INDEX idx_team_members_role ON team_members(team_id, role);

CREATE INDEX idx_tasks_team_status_done_at ON tasks(team_id, status, done_at);
CREATE INDEX idx_tasks_team_assignee_status ON tasks(team_id, assignee_id, status);
CREATE INDEX idx_tasks_team_updated_at_id ON tasks(team_id, updated_at DESC, id DESC);
CREATE INDEX idx_tasks_created_at_team_created_by ON tasks(created_at, team_id, created_by);
CREATE INDEX idx_tasks_assignee_team ON tasks(assignee_id, team_id);

CREATE INDEX idx_task_history_task_created_at ON task_history(task_id, created_at);
CREATE INDEX idx_task_comments_task_created_at ON task_comments(task_id, created_at);
