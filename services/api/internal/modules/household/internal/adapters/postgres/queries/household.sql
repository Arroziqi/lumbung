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

-- name: LockOwners :many
-- BR-013: lock the active owner rows before any change that could remove an owner.
SELECT id, user_id FROM household.members
WHERE household_id = @household_id AND role = 'owner' AND removed_at IS NULL
ORDER BY id
FOR UPDATE;

-- name: GetMemberForUpdate :one
SELECT id, household_id, user_id, role, joined_at FROM household.members
WHERE id = @id AND household_id = @household_id AND removed_at IS NULL
FOR UPDATE;

-- name: SetMemberRole :exec
UPDATE household.members SET role = @role
WHERE id = @id AND household_id = @household_id AND removed_at IS NULL;

-- name: RemoveMember :exec
UPDATE household.members SET removed_at = @removed_at, removed_by = @removed_by
WHERE id = @id AND household_id = @household_id AND removed_at IS NULL;

-- name: ListMembers :many
SELECT id, household_id, user_id, role, joined_at FROM household.members
WHERE household_id = @household_id AND removed_at IS NULL
ORDER BY joined_at, id;

-- name: UpdateHousehold :exec
UPDATE household.households
SET name = coalesce(sqlc.narg('name'), name),
    timezone = coalesce(sqlc.narg('timezone'), timezone),
    updated_at = @updated_at
WHERE id = @id;
