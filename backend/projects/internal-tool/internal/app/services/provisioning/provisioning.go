// Package provisioning coordinates durable preparation without granting access.
package provisioning

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
)

const (
	Requested = "REQUESTED"
	TenantCreated = "TENANT_CREATED"
	MetadataVerified = "METADATA_VERIFIED"
	Activating = "ACTIVATING"
	Activated = "ACTIVATED"
)

var (
	ErrConflict = errors.New("provisioning request or remote state conflict")
	ErrInvalid = errors.New("invalid provisioning request")
	ErrUnavailable = errors.New("provisioning dependency unavailable")
	codePattern = regexp.MustCompile("^[a-z][a-z0-9_-]{1,63}$")
)

type Registry interface {
	Create(context.Context, string) (platformregistry.Tenant,error)
}

type Record struct {
	ProjectID, Reference, Name, TenantID, Stage string
}

type Service struct {
	db *sql.DB
	projectID string
	registry Registry
	directory workflow.Directory
}

func validID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == value
}

func New(db *sql.DB, projectID string, registry Registry, directory workflow.Directory) (*Service,error) {
	if db == nil || !validID(projectID) {
		return nil,ErrInvalid
	}
	return &Service{db:db, projectID:projectID, registry:registry, directory:directory},nil
}

func validName(value string) bool {
	return strings.TrimSpace(value)==value && utf8.ValidString(value) && utf8.RuneCountInString(value)>=1 &&
		utf8.RuneCountInString(value)<=150 && !strings.ContainsFunc(value,unicode.IsControl)
}

func (s *Service) read(ctx context.Context, reference string) (Record,error) {
	var r Record
	err := s.db.QueryRowContext(ctx,`SELECT project_id::text,external_reference,name,COALESCE(tenant_id::text,''),stage
FROM internal_tool.tenant_provisioning WHERE project_id=$1 AND external_reference=$2`,s.projectID,reference).
		Scan(&r.ProjectID,&r.Reference,&r.Name,&r.TenantID,&r.Stage)
	return r,err
}

// Prepare records intent before any remote call. Concurrent attempts can only
// recover the same tenant, and never overwrite frozen input or advance access.
func (s *Service) Prepare(ctx context.Context, reference,name string) (Record,error) {
	if !codePattern.MatchString(reference) || !validName(name) { return Record{},ErrInvalid }
	if s.registry==nil { return Record{},ErrUnavailable }
	_,err:=s.db.ExecContext(ctx,`INSERT INTO internal_tool.tenant_provisioning(project_id,external_reference,name)
VALUES($1,$2,$3) ON CONFLICT(project_id,external_reference) DO NOTHING`,s.projectID,reference,name)
	if err!=nil{return Record{},err}
	r,err:=s.read(ctx,reference)
	if err!=nil{return Record{},err}
	if r.Name!=name{return Record{},ErrConflict}
	if r.Stage!=Requested{return r,nil}
	remote,err:=s.registry.Create(ctx,reference)
	if err!=nil{return Record{},err}
	if remote.ProjectId!=s.projectID || remote.ExternalReference!=reference || !validID(remote.TenantId) ||
		string(remote.Status)!="DISABLED" || remote.Version!=1 || remote.SessionGeneration!=1 {
		return Record{},ErrConflict
	}
	_,err=s.db.ExecContext(ctx,`UPDATE internal_tool.tenant_provisioning SET tenant_id=$3,stage='TENANT_CREATED',updated_at=now()
WHERE project_id=$1 AND external_reference=$2 AND stage='REQUESTED'`,s.projectID,reference,remote.TenantId)
	if err!=nil{return Record{},err}
	r,err=s.read(ctx,reference)
	if err!=nil{return Record{},err}
	if r.TenantID!=remote.TenantId || (r.Stage!=TenantCreated && r.Stage!=MetadataVerified && r.Stage!=Activating && r.Stage!=Activated){return Record{},ErrConflict}
	return r,nil
}

// Verify records matching project business metadata. It does not activate the
// technical tenant, issue grants, or claim that current access is enabled.
func (s *Service) Verify(ctx context.Context, reference string) (Record,error) {
	if !codePattern.MatchString(reference){return Record{},ErrInvalid}
	if s.directory==nil{return Record{},ErrUnavailable}
	r,err:=s.read(ctx,reference)
	if err!=nil{return Record{},err}
	if r.Stage==MetadataVerified || r.Stage==Activating || r.Stage==Activated{return r,nil}
	if r.Stage!=TenantCreated || !validID(r.TenantID){return Record{},ErrConflict}
	rows,err:=s.directory(ctx,[]string{r.TenantID})
	if err!=nil{return Record{},err}
	row,ok:=rows[r.TenantID]
	if !ok || row.ID!=r.TenantID || row.Code!=r.Reference || row.Name!=r.Name || row.Status!="ACTIVE" || row.Version!=1 {
		return Record{},ErrConflict
	}
	_,err=s.db.ExecContext(ctx,`UPDATE internal_tool.tenant_provisioning SET stage='METADATA_VERIFIED',updated_at=now()
WHERE project_id=$1 AND external_reference=$2 AND tenant_id=$3 AND stage='TENANT_CREATED'`,s.projectID,reference,r.TenantID)
	if err!=nil{return Record{},err}
	verified,err:=s.read(ctx,reference)
	if err!=nil{return Record{},err}
	if verified.Stage!=MetadataVerified || verified.TenantID!=r.TenantID{return Record{},ErrConflict}
	return verified,nil
}

// Registrar receives only frozen business metadata and the recorded tenant UUID.
type Registrar func(context.Context,string,string,string) error

// Register performs the independent project's idempotent registration and
// verifies its directory response. A lost acknowledgment leaves a retryable
// TENANT_CREATED record; neither this operation nor Verify enables access.
func (s *Service) Register(ctx context.Context,reference string, register Registrar)(Record,error){
	if !codePattern.MatchString(reference){return Record{},ErrInvalid}
	if register==nil||s.directory==nil{return Record{},ErrUnavailable}
	r,err:=s.read(ctx,reference)
	if err!=nil{return Record{},err}
	if r.Stage==MetadataVerified||r.Stage==Activating||r.Stage==Activated{return r,nil}
	if r.Stage!=TenantCreated||!validID(r.TenantID){return Record{},ErrConflict}
	if err=register(ctx,r.TenantID,r.Reference,r.Name);err!=nil{return Record{},err}
	return s.Verify(ctx,reference)
}
