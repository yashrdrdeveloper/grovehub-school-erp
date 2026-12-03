package impl

import (
	accountproducer "grovehub/services/identity/internal/app/events/producers/account"
	resourceproducer "grovehub/services/identity/internal/app/events/producers/resource/impl"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/account/operations/transition"
	"grovehub/services/identity/internal/app/services/accountrole/operations/replace"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/cutover"
	"grovehub/services/identity/internal/app/services/approval/operations/execute"
	executeimpl "grovehub/services/identity/internal/app/services/approval/operations/execute/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	protectimpl "grovehub/services/identity/internal/app/services/authorization/operations/protect/impl"
	"grovehub/services/identity/internal/app/services/registration/operations/invitation"
	"grovehub/services/identity/internal/app/services/role/operations/lifecycle"
)

func (b *builder) newApprovalExecutor(repositories repositories, reader accountrepo.Reader, authorizer authorization.Service, gate *cutover.Gate, mapper accountmapper.Mapper, events accountproducer.ChangedProducer, approved *invitation.Approved) approval.Executor {
	guard := protectimpl.New(repositories.authority, repositories.administrator)
	readiness := repositories.readiness
	effects := execute.Effects{
		PendingInvitation: approved,
		Audit:             resourceproducer.New(b.audit),
		AccountLifecycle:  transition.NewNormalized(guard, readiness, authorizer, reader, repositories.status, repositories.accountRoles, repositories.sessions, mapper, events),
		RoleLifecycle:     lifecycle.New(guard, repositories.roleLifecycle),
		Permissions:       repositories.draftWriter,
		Assignment:        replace.New(guard, repositories.assignmentWriter),
	}
	executor := executeimpl.New(repositories.approval, repositories.authority, guard, readiness, authorizer, repositories.authorization, reader, repositories.roles, repositories.accountRoles, effects)
	return cutover.Wrap(gate, executor)
}
