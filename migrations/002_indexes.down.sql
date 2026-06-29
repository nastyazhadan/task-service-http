DROP INDEX idx_tasks_assignee_team ON tasks;
DROP INDEX idx_tasks_created_at_team_created_by ON tasks;
DROP INDEX idx_tasks_team_updated_at_id ON tasks;

DROP INDEX idx_task_comments_task_created_at ON task_comments;
DROP INDEX idx_task_history_task_created_at ON task_history;

DROP INDEX idx_tasks_updated_at ON tasks;
DROP INDEX idx_tasks_team_created_at ON tasks;
DROP INDEX idx_tasks_created_by_team_created_at ON tasks;
DROP INDEX idx_tasks_team_assignee_status ON tasks;
DROP INDEX idx_tasks_team_status_done_at ON tasks;

DROP INDEX idx_team_members_role ON team_members;
DROP INDEX idx_team_members_user ON team_members;
DROP INDEX idx_teams_created_by ON teams;
