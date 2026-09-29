package handlers

import (
	mcontext "github.com/abelith/etu-bot/pkg/maxlib/context"
	"github.com/abelith/etu-bot/pkg/maxlib/core"
)

func InhabitantFilter() core.Filter {
	return func(c *mcontext.Context) bool {
		role, ok := c.State().Get("user_role")
		if !ok {
			return false
		}

		return role == "inhabitant"
	}
}

func OrgMemberFilter() core.Filter {
	return func(c *mcontext.Context) bool {
		role, ok := c.State().Get("user_role")
		if !ok {
			return false
		}

		return role == "org_member"
	}
}
