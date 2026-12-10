package helpers

import (
	"context"
	"reflect"

	"gorm.io/gorm"
)

type contextKey struct{}

type State struct {
	db          *gorm.DB
	owner       poolIdentity
	afterCommit []func()
}

type poolIdentity struct {
	typeOf  reflect.Type
	pointer uintptr
	valid   bool
}

func identity(db *gorm.DB) poolIdentity {
	if db == nil || db.Statement == nil || db.Statement.ConnPool == nil {
		return poolIdentity{}
	}

	value := reflect.ValueOf(db.Statement.ConnPool)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return poolIdentity{}
	}

	return poolIdentity{typeOf: value.Type(), pointer: value.Pointer(), valid: true}
}

func (owner poolIdentity) matches(db *gorm.DB) bool {
	other := identity(db)
	return owner.valid && other.valid && owner.typeOf == other.typeOf && owner.pointer == other.pointer
}

func FromContext(ctx context.Context) (*State, bool) {
	state, ok := ctx.Value(contextKey{}).(*State)

	return state, ok && state != nil
}

func Bind(ctx context.Context, owner, db *gorm.DB) (context.Context, *State) {
	state := &State{db: db, owner: identity(owner)}

	return context.WithValue(ctx, contextKey{}, state), state
}

func (state *State) Database(ctx context.Context, fallback *gorm.DB, foreign error) *gorm.DB {
	if !state.owner.matches(fallback) {
		if fallback == nil {
			return &gorm.DB{Error: foreign}
		}
		result := fallback.WithContext(ctx)
		result.AddError(foreign)
		return result
	}

	return state.db.WithContext(ctx)
}

func (state *State) OwnsDatabase(db *gorm.DB) bool {
	return state.owner.matches(db)
}

func (state *State) AddCallback(callback func()) {
	state.afterCommit = append(state.afterCommit, callback)
}

func (state *State) PublishCallbacks() {
	for _, callback := range state.afterCommit {
		callback()
	}
}

func DetachedContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, contextKey{}, nil)
}
