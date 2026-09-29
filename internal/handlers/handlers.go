package handlers

import (
	"github.com/abelith/etu-bot/pkg/maxlib/core"
)

func NewHandlers(
	suc StarHandlersUseCases,
	umuc UserMenuUseCases,
	omuc OrgMenuUseCases,
	muc MiscHandlersUseCases,
	fuc FilterUseCases,
	cuc CallbackUseCases,
) *core.Router {
	sh := (&StartHandlers{UseCases: suc}).Router()
	umh := (&UserMenuHandlers{UseCases: umuc}).Router()
	omh := (&OrgMenuHandlers{UseCases: omuc}).Router()
	mh := (&MiscHandlers{UseCases: muc}).Router()
	ch := (&CallbackHandlers{UseCases: cuc}).Router()
	rt := &core.Router{}
	rt.Use(MwUserRole(fuc))
	rt.Handle(sh)
	rt.Handle(umh, InhabitantFilter())
	rt.Handle(omh, OrgMemberFilter())
	rt.Handle(ch)
	rt.Handle(mh)
	return rt
}
