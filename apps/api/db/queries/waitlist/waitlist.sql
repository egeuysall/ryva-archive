-- name: CreateWaitlistEntry :one
INSERT INTO waitlist (
    email,
    name
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetWaitlistEntryByEmail :one
SELECT * FROM waitlist
WHERE email = $1 LIMIT 1;

-- name: CountWaitlistEntries :one
SELECT COUNT(*) FROM waitlist;

-- name: IsWaitlistFull :one
SELECT COUNT(*) >= 500 AS is_full FROM waitlist;
