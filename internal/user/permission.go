package user

import (
	"context"
	"database/sql"
)

type PermissionChecker struct {
	db   *sql.DB
	stmt *sql.Stmt
}

func NewPermissionChecker(ctx context.Context, db *sql.DB) (*PermissionChecker, error) {
	const q = `
WITH
owner AS (
  SELECT CASE
    WHEN ?1 IS NOT NULL THEN ?1
    ELSE (SELECT ro.owner_user_id
          FROM resource_ownership ro
          WHERE ro.resource = ?2 AND ro.ref = ?3)
  END AS owner_id
),
cand AS (
  SELECT rp.allow AS allow, p.scope, NULL AS scope_ref
  FROM user_roles ur
  JOIN role_permissions rp ON rp.role_id = ur.role_id
  JOIN permissions p ON p.id = rp.permission_id
  WHERE ur.user_id = ?4 AND p.resource = ?2 AND p.action = ?5
  UNION ALL
  SELECT up.allow, p.scope, up.scope_ref
  FROM user_permissions up
  JOIN permissions p ON p.id = up.permission_id
  WHERE up.user_id = ?4 AND p.resource = ?2 AND p.action = ?5
),
matched AS (
  SELECT allow
  FROM cand, owner
  WHERE (scope='any')
     OR (scope='ref' AND scope_ref = ?3)
     OR (scope='own' AND owner.owner_id = ?4)
),
decide AS (
  SELECT
    CASE
      WHEN EXISTS (SELECT 1 FROM matched WHERE allow = 0) THEN 0
      WHEN EXISTS (SELECT 1 FROM matched WHERE allow = 1) THEN 1
      ELSE 0
    END AS decision
)
SELECT decision FROM decide;
`
	stmt, err := db.PrepareContext(ctx, q)
	if err != nil {
		return nil, err
	}
	return &PermissionChecker{db: db, stmt: stmt}, nil
}

// ownerUserID: pass nil if unknown; ref: pass "" if not applicable
func (c *PermissionChecker) Can(ctx context.Context, userID int64, resource, action, ref string, ownerUserID *int64) (bool, error) {
	var owner any
	if ownerUserID != nil {
		owner = *ownerUserID
	} else {
		owner = nil
	}
	var decision int
	if err := c.stmt.QueryRowContext(ctx, owner, resource, ref, userID, action).Scan(&decision); err != nil {
		return false, err
	}
	return decision == 1, nil
}
