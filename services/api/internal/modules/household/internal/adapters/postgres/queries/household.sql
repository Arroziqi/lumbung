-- name: CreateHousehold :exec
INSERT INTO household.households (id, name, timezone, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5);

-- name: AddMember :exec
INSERT INTO household.members (id, household_id, user_id, role, joined_at)
VALUES ($1, $2, $3, $4, $5);

-- name: GetHouseholdForMember :one
SELECT h.id, h.name, h.timezone, h.currency, h.created_at, m.role
FROM household.households h
JOIN household.members m ON m.household_id = h.id AND m.removed_at IS NULL
WHERE h.id = @household_id AND m.user_id = @user_id;

-- name: ListHouseholdsForUser :many
SELECT h.id, h.name, h.timezone, h.currency, h.created_at, m.role
FROM household.members m
JOIN household.households h ON h.id = m.household_id
WHERE m.user_id = @user_id AND m.removed_at IS NULL
ORDER BY m.joined_at, h.id;
