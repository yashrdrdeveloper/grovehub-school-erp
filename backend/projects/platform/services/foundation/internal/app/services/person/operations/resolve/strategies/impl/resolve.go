package impl

import (
	"context"
	"strings"

	coreerrors "grovehub/libs/core/errors"
	coreheaders "grovehub/libs/core/headercontext"
	corepipeline "grovehub/libs/core/pipeline"
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	personerrors "grovehub/services/foundation/internal/app/constants/error"
	persondto "grovehub/services/foundation/internal/app/dto/person"
	resolveflow "grovehub/services/foundation/internal/app/services/person/operations/resolve/flows"
	strategies "grovehub/services/foundation/internal/app/services/person/operations/resolve/strategies"
)

type Searcher interface {
	Search(context.Context, persondto.SearchPersonsRequest) (coresearch.Result[persondto.Person], error)
}

type Creator interface {
	Create(context.Context, persondto.CreatePersonRequest) (persondto.Person, bool, error)
}

// @Strategy
type Resolver struct {
	searcher Searcher
	creator  Creator
}

var _ strategies.ResolveStrategy = (*Resolver)(nil)

func New(searcher Searcher, creator Creator) strategies.ResolveStrategy {
	return &Resolver{searcher: searcher, creator: creator}
}

func (strategy *Resolver) Lookup(ctx context.Context, state *resolveflow.Resolve) corepipeline.Outcome[persondto.Person] {
	if utils.IsNull(strategy) || utils.IsNull(strategy.searcher) {
		return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerrors.PersonReadFailed))
	}
	result, err := strategy.searcher.Search(ctx, state.SearchRequest())
	if err != nil {
		return corepipeline.Fail[persondto.Person](err)
	}
	if len(result.Items) > 1 {
		return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerrors.PersonContactConflict))
	}
	if len(result.Items) == 1 {
		for _, email := range result.Items[0].Contacts.Emails {
			if strings.EqualFold(email.Value, state.Request.RequestBody.Email) {
				state.Result = result.Items[0]
				return corepipeline.Return(state.Result, false)
			}
		}
		return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerrors.PersonContactConflict))
	}
	return corepipeline.Next[persondto.Person]()
}

func (strategy *Resolver) Create(ctx context.Context, state *resolveflow.Resolve) corepipeline.Outcome[persondto.Person] {
	if utils.IsNull(strategy) || utils.IsNull(strategy.creator) {
		return corepipeline.Fail[persondto.Person](coreerrors.NewError(personerrors.PersonCreateFailed))
	}
	input := state.Request.RequestBody
	contacts := persondto.Contacts{Emails: []persondto.ContactValue{{Value: input.Email, IsPrimary: true}}}
	if utils.IsNotEmpty(input.PhoneNumber) {
		contacts.Phones = []persondto.ContactValue{{Value: input.PhoneNumber, IsPrimary: true}}
	}
	person, created, err := strategy.creator.Create(coreheaders.WithoutIdempotencyKey(ctx), persondto.CreatePersonRequest{
		RequestBody: persondto.CreatePerson{PersonNames: input.Names, Contacts: contacts},
	})
	if err != nil {
		return corepipeline.Fail[persondto.Person](err)
	}
	state.Result = person
	state.Created = created
	return corepipeline.Return(person, created)
}
