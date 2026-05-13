-- name: CreateFeed :one
insert into feeds(id,created_at,updated_at,username,theurl,user_id)
values($1,$2,$3,$4,$5,$6)
RETURNING *;

-- name: GetFeed :many
select * from feeds; 