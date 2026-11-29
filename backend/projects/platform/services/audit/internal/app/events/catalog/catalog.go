// Package catalog defines the immutable event registration boundary.
package catalog

import (
	"context"
	"errors"
	"regexp"

	"grovehub/services/audit/internal/app/entity"
	validator "grovehub/services/audit/internal/app/validators/events"
)

type Projector func(context.Context, []byte) (entity.Activity, error)

type Registration struct {
	Type string
	Topic string
	Project Projector
}

type Catalog struct {
	byType map[string]Registration
	byTopic map[string]string
}

var eventType = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*\.v[1-9][0-9]*$`)
var topicName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,127}$`)

func New(registrations ...Registration) (*Catalog,error) {
	if len(registrations)==0 { return nil,errors.New("audit event registrations required") }
	c:=&Catalog{byType:make(map[string]Registration,len(registrations)),byTopic:make(map[string]string,len(registrations))}
	for _,registration:=range registrations {
		if len(registration.Type)>128 || !eventType.MatchString(registration.Type) ||
			!topicName.MatchString(registration.Topic) || registration.Project==nil {
			return nil,errors.New("invalid audit event registration")
		}
		if _,ok:=c.byType[registration.Type];ok { return nil,errors.New("duplicate audit event type") }
		if _,ok:=c.byTopic[registration.Topic];ok { return nil,errors.New("duplicate audit topic") }
		c.byType[registration.Type]=registration
		c.byTopic[registration.Topic]=registration.Type
	}
	return c,nil
}

func (c *Catalog) Topics() map[string]string {
	result:=make(map[string]string)
	if c!=nil {
		for topic,kind:=range c.byTopic { result[topic]=kind }
	}
	return result
}

func (c *Catalog) Topic(kind string)(string,bool) {
	if c==nil { return "",false }
	registration,ok:=c.byType[kind]
	return registration.Topic,ok
}

func (c *Catalog) Project(ctx context.Context,kind string,raw []byte)(entity.Activity,error) {
	if ctx==nil { return entity.Activity{},validator.ErrInvalidEvent }
	if err:=ctx.Err();err!=nil { return entity.Activity{},err }
	if c==nil { return entity.Activity{},validator.ErrInvalidEvent }
	registration,ok:=c.byType[kind]
	if !ok { return entity.Activity{},validator.ErrInvalidEvent }
	return registration.Project(ctx,raw)
}
