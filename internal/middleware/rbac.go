package middleware

import (
	"net/http" 

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/davecgh/go-spew/spew"
) 

func RBACMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {

		// user_id already set by AuthMiddleware
		vRoles, ok := c.Get("roles")
		 
		spew.Dump(c.Get("user"))
		 
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "roles not found in token"})
			return
		}

		roles := vRoles.([]string)

		obj := c.FullPath()     // route path
		act := c.Request.Method // GET, POST, PUT, DELETE

		// Multi-role RBAC: check each assigned role
		for _, role := range roles {
			allowed, err := enforcer.Enforce(role, obj, act)

			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "rbac error"})
				return
			}

			if allowed {
				// at least 1 role allowed → user allowed
				c.Next()
				return
			}
		}

		// If all roles denied
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "access denied"})
	}
}
