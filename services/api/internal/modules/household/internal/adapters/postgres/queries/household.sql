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

-- name: CreateInvitation :exec
INSERT INTO household.invitations (id, household_id, kind, email, role, token_hash, status, invited_by, expires_at, created_at)
VALUES (@id, @household_id, @kind, @email, @role, @token_hash, 'pending', @invited_by, @expires_at, @created_at);

-- name: ListInvitations :many
SELECT id, household_id, kind, email, role, status, invited_by, expires_at, last_sent_at, created_at
FROM household.invitations
WHERE household_id = @household_id
ORDER BY created_at DESC, id DESC;

-- name: GetInvitationForUpdate :one
SELECT id, household_id, kind, email, role, status, invited_by, expires_at, last_sent_at, created_at
FROM household.invitations
WHERE id = @id AND household_id = @household_id
FOR UPDATE;

-- name: GetInvitationByTokenHash :one
SELECT i.id, i.household_id, i.kind, i.email, i.role, i.status, i.invited_by, i.expires_at, i.last_sent_at, i.created_at, h.name AS household_name
FROM household.invitations i
JOIN household.households h ON h.id = i.household_id
WHERE i.token_hash = @token_hash;

-- name: GetInvitationByTokenHashForUpdate :one
SELECT id, household_id, kind, email, role, status, invited_by, expires_at, last_sent_at, created_at
FROM household.invitations
WHERE token_hash = @token_hash
FOR UPDATE;

-- name: RevokeInvitation :exec
UPDATE household.invitations SET status = 'revoked', revoked_at = @revoked_at
WHERE id = @id AND household_id = @household_id AND status = 'pending';

-- name: AcceptInvitation :exec
UPDATE household.invitations SET status = 'accepted', accepted_by = @accepted_by, accepted_at = @accepted_at
WHERE id = @id AND status = 'pending';

-- name: IsActiveMember :one
SELECT EXISTS (
    SELECT 1 FROM household.members WHERE household_id = @household_id AND user_id = @user_id AND removed_at IS NULL
);

-- name: LockHousehold :exec
-- SRS-HH-015: serialize invitation creation per household before counting.
SELECT id FROM household.households WHERE id = @id FOR UPDATE;

-- name: CountPendingInvitations :one
SELECT count(*) FROM household.invitations
WHERE household_id = @household_id AND status = 'pending' AND expires_at > @now;

-- name: GetInvitation :one
SELECT id, household_id, kind, email, role, status, invited_by, expires_at, last_sent_at, created_at
FROM household.invitations
WHERE id = @id AND household_id = @household_id;

-- name: ReissueInvitation :exec
UPDATE household.invitations SET token_hash = @token_hash, expires_at = @expires_at
WHERE id = @id AND household_id = @household_id AND status = 'pending';

-- name: MarkInvitationSent :exec
UPDATE household.invitations SET last_sent_at = @sent_at
WHERE id = @id AND status = 'pending';

-- name: ShareHousehold :one
SELECT EXISTS (
    SELECT 1 FROM household.members a
    JOIN household.members b ON b.household_id = a.household_id AND b.removed_at IS NULL
    WHERE a.user_id = @a AND b.user_id = @b AND a.removed_at IS NULL
);
