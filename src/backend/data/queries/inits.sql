-- name: CreateInit :one
INSERT INTO Inits DEFAULT VALUES RETURNING *;
