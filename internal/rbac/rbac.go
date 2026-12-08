package rbac

import (
	"deshiadvisor_backend/internal/models"

	"github.com/casbin/casbin/v2"
	// adapter "github.com/casbin/gorm-adapter/v3" // FIXED
	"gorm.io/gorm"
)

// // NewEnforcer creates a Casbin enforcer using gorm-adapter with PostgreSQL.
// func NewEnforcer(db *gorm.DB) (*casbin.Enforcer, error) {

// 	// FIX: Use gorm adapter
// 	a, err := adapter.NewAdapterByDBUseTableName(db, "", "casbin_rules")
// 	if err != nil {
// 		return nil, fmt.Errorf("adapter: %w", err)
// 	}

// 	// FIX: Casbin model
// 	m := casbin.NewModel()
// 	m.AddDef("r", "r", "sub, obj, act")
// 	m.AddDef("p", "p", "sub, obj, act")
// 	m.AddDef("g", "g", "_, _")
// 	m.AddDef("e", "e", "some(where (p.eft == allow))")
// 	m.AddDef("m", "m", "g(r.sub, p.sub) && keyMatch2(r.obj, p.obj) && regexMatch(r.act, p.act)")

// 	// Create enforcer
// 	e, err := casbin.NewEnforcer(m, a)
// 	if err != nil {
// 		return nil, fmt.Errorf("enforcer: %w", err)
// 	}

// 	// Load policy from DB
// 	if err := e.LoadPolicy(); err != nil {
// 		return nil, fmt.Errorf("load policy: %w", err)
// 	}

// 	return e, nil
// }

// SyncFromDB loads RolePermission + Permission into Casbin policy.
func SyncFromDB(db *gorm.DB, e *casbin.Enforcer) error {

	// FIX: Remove old policies
	if _, err := e.RemoveFilteredPolicy(0); err != nil {
		return err
	}

	var rps []models.RolePermission
	if err := db.Preload("Role").Preload("Permission").Find(&rps).Error; err != nil {
		return err
	}

	// ADD Policy: role → path → method
	for _, rp := range rps {
		if rp.Role.Key == "" || rp.Permission.Path == "" || rp.Permission.Method == "" {
			continue
		}

		_, err := e.AddPolicy(
			rp.Role.Key,
			rp.Permission.Path,
			rp.Permission.Method,
		)

		if err != nil {
			return err
		}
	}

	// ADD grouping policy: role maps to itself
	var roles []models.Role
	if err := db.Find(&roles).Error; err == nil {
		for _, r := range roles {
			_, _ = e.AddGroupingPolicy(r.Key, r.Key)
		}
	}

	// FIX: Save policy into DB
	return e.SavePolicy()
}
