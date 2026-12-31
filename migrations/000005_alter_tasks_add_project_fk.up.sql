ALTER TABLE Tasks 
ADD CONSTRAINT fk_tasks_project_id
FOREIGN KEY (project_id)
REFERENCES Projects(id)
ON DELETE CASCADE;

