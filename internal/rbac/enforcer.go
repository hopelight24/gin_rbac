package rbac

import (
	"path/filepath"
	"runtime"

	"github.com/casbin/casbin/v2"
)

func NewEnforcer() (*casbin.Enforcer, error) {
	_, filename, _, _ := runtime.Caller(0)
	basePath := filepath.Dir(filepath.Dir(filename)) // internal/

	modelPath := filepath.Join(basePath, "..", "casbin", "model.conf")
	policyPath := filepath.Join(basePath, "..", "casbin", "policy.csv")

	return casbin.NewEnforcer(modelPath, policyPath)
}
