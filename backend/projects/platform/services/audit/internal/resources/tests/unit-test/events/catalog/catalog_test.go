package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"grovehub/services/audit/internal/app/entity"
	"grovehub/services/audit/internal/app/events/catalog"
	validator "grovehub/services/audit/internal/app/validators/events"
)

const (
	kind = "example.resource.changed.v1"
	topic = "example_resource_changed"
	eventID = "e93696cc-15f0-4e06-9577-0d5cfc2a83c8"
	assetID = "e93696cc-15f0-4e06-9577-0d5cfc2a83c9"
	auditID = "e93696cc-15f0-4e06-9577-0d5cfc2a83ca"
)

func registration(project catalog.Projector) catalog.Registration {
	return catalog.Registration{Type:kind, Topic:topic, Project:project}
}

func TestRegistrationValidation(t *testing.T) {
	project := func(context.Context, []byte) (entity.Activity,error) { return entity.Activity{},nil }
	valid := registration(project)
	for _, registrations := range [][]catalog.Registration{
		nil,
		{{Type:kind, Topic:topic}},
		{{Type:"unversioned", Topic:topic, Project:project}},
		{{Type:kind, Topic:"invalid topic", Project:project}},
		{valid, {Type:kind, Topic:"another_topic", Project:project}},
		{valid, {Type:"another.event.v1", Topic:topic, Project:project}},
	} {
		if _,err:=catalog.New(registrations...);err==nil {
			t.Fatalf("invalid registrations accepted: %+v",registrations)
		}
	}
	c,err:=catalog.New(valid)
	if err!=nil { t.Fatal(err) }
	if got,ok:=c.Topic(kind);!ok || got!=topic { t.Fatal(got,ok) }
	if got,ok:=c.Kind(topic);!ok || got!=kind { t.Fatal(got,ok) }
	delete(c.Topics(),topic)
	if _,ok:=c.Kind(topic);!ok { t.Fatal("catalog mutated by caller") }
	if _,ok:=c.Topic("unknown");ok { t.Fatal("unknown type resolved") }
	if _,ok:=c.Kind("unknown");ok { t.Fatal("unknown topic resolved") }
	var empty *catalog.Catalog
	if len(empty.Topics())!=0 { t.Fatal("nil catalog returned topics") }
	if _,ok:=empty.Topic(kind);ok { t.Fatal("nil catalog returned topic") }
	if _,ok:=empty.Kind(topic);ok { t.Fatal("nil catalog returned type") }
}

func TestProjectionEnvelopeAndIdentity(t *testing.T) {
	now:=time.Now().UTC().Truncate(time.Second)
	input:=map[string]any{"projectId":assetID,"eventId":eventID,"eventType":kind,"version":1,"aggregateId":assetID,"occurredAt":now,"data":map[string]any{}}
	raw,err:=json.Marshal(input)
	if err!=nil { t.Fatal(err) }
	value:=entity.Activity{ProjectID:assetID,AuditID:auditID,SourceEventID:eventID,AssetID:assetID,AuditType:kind,TenantID:"tenant",AssetType:"RESOURCE",Source:"example",Operation:"UPDATED",OccurredAt:now}
	calls:=0
	var failure error
	c,err:=catalog.New(registration(func(context.Context,[]byte)(entity.Activity,error){ calls++;return value,failure }))
	if err!=nil { t.Fatal(err) }
	ctx:=context.Background()
	if got,err:=c.Project(ctx,kind,raw);err!=nil || got.AuditID!=auditID { t.Fatal(got,err) }
	for _, bad:=range [][]byte{nil,[]byte("invalid"),make([]byte,512*1024+1)} {
		if _,err:=c.Project(ctx,kind,bad);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal(err) }
	}
	if _,err:=c.Project(ctx,"unknown",raw);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal(err) }
	input["projectId"]=""
	missing,_:=json.Marshal(input)
	if _,err:=c.Project(ctx,kind,missing);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal("missing project accepted",err) }
	input["projectId"]=assetID
	input["eventType"]="another.event.v1"
	wrong,_:=json.Marshal(input)
	if _,err:=c.Project(ctx,kind,wrong);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal(err) }
	if calls!=1 { t.Fatal("bad envelope reached projector") }
	value.ProjectID=eventID
	if _,err:=c.Project(ctx,kind,raw);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal("forged project accepted",err) }
	value.ProjectID=assetID
	value.SourceEventID=assetID
	if _,err:=c.Project(ctx,kind,raw);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal("forged projection accepted",err) }
	value.SourceEventID=eventID
	value.TenantID=""
	if _,err:=c.Project(ctx,kind,raw);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal("unscoped projection accepted",err) }
	value.TenantID="tenant"
	failure=errors.New("transient projector error")
	if _,err:=c.Project(ctx,kind,raw);!errors.Is(err,failure){ t.Fatal(err) }
	cancelled,cancel:=context.WithCancel(ctx);cancel()
	if _,err:=c.Project(cancelled,kind,raw);!errors.Is(err,context.Canceled){ t.Fatal(err) }
	if _,err:=c.Project(nil,kind,raw);!errors.Is(err,validator.ErrInvalidEvent){ t.Fatal(err) }
}
