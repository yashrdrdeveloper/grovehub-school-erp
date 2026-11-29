package platform

import (
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "sort"
 "strings"

 "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
 "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
)

// SchoolGrant is deployment-owned configuration, not a registry entry that an
// operator can modify. Separate keys are required for every binding.
type SchoolGrant struct {
 EnvironmentCode string `json:"environmentCode"`
 TemplateID string `json:"templateId"`
 SchoolID string `json:"schoolId"`
 Operation string `json:"operation"`
 Origin string `json:"origin"`
 KeyID string `json:"keyId"`
 PrivateKey string `json:"privateKey"`
 Registry *platformregistry.Config `json:"registry,omitempty"`
 Requesters []string `json:"requesters"`
 Reviewers []string `json:"reviewers"`
 Executors []string `json:"executors"`
}
type ReservedCredential struct{KeyID,PrivateKey string}

func ParseSchoolGrants(raw string,reserved []ReservedCredential,directoryOrigin string)(map[workflow.SchoolBindingKey]workflow.SchoolBinding,error){
 var grants []SchoolGrant
 if strings.TrimSpace(raw)!="" {
  if len(raw)>256*1024{return nil,errors.New("invalid or conflicting school grant configuration")}
  d:=json.NewDecoder(strings.NewReader(raw));d.DisallowUnknownFields()
  var extra any
  if d.Decode(&grants)!=nil||grants==nil||d.Decode(&extra)!=io.EOF||len(grants)>100{return nil,errors.New("invalid school grants")}
 }
 bindings:=map[workflow.SchoolBindingKey]workflow.SchoolBinding{}
 usedIDs:=map[string]bool{}
 usedKeys:=map[string]bool{}
 for _,r:=range reserved{
  if r.KeyID!=""{usedIDs[r.KeyID]=true}
  if b,err:=base64.RawURLEncoding.DecodeString(r.PrivateKey);err==nil&&len(b)==64{usedKeys[string(b[32:])]=true}
 }
 for _,g:=range grants{
  if g.Operation!="registry.rename"&&g.Operation!="registry.status"{return nil,errors.New("unsupported school operation")}
  if (directoryOrigin==""||strings.TrimRight(g.Origin,"/")!=strings.TrimRight(directoryOrigin,"/")){return nil,errors.New("rename requires matching authoritative directory origin")}
  key,err:=base64.RawURLEncoding.DecodeString(g.PrivateKey)
  if err!=nil||len(key)!=64||usedIDs[g.KeyID]||usedKeys[string(key[32:])]{return nil,errors.New("school grant credential must be independent")}
  usedIDs[g.KeyID]=true;usedKeys[string(key[32:])]=true
  union:=map[string]bool{}
  for _,role:=range [][]string{g.Requesters,g.Reviewers,g.Executors}{
   if len(role)==0||len(role)>100{return nil,errors.New("invalid school operator role")}
   seen:=map[string]bool{}
   for _,id:=range role{if !canonicalID(id)||seen[id]{return nil,errors.New("invalid school operator role")};seen[id]=true;union[id]=true}
  }
  ids:=make([]string,0,len(union));for id:=range union{ids=append(ids,id)};sort.Strings(ids)
  config:=SchoolConfig{EnvironmentCode:g.EnvironmentCode,TemplateID:g.TemplateID,SchoolID:g.SchoolID,Origin:g.Origin,KeyID:g.KeyID,PrivateKey:g.PrivateKey,OperatorIDs:strings.Join(ids,",")}
  var one map[workflow.SchoolBindingKey]workflow.SchoolBinding
  if g.Operation=="registry.status"{
   if g.Registry==nil{return nil,errors.New("status requires a Platform Registry credential")}
   registryKey,err:=base64.RawURLEncoding.Strict().DecodeString(g.Registry.PrivateKey)
   if err!=nil||len(registryKey)!=64||usedIDs[g.Registry.KeyID]||usedKeys[string(registryKey[32:])]{return nil,errors.New("Registry lifecycle credential must be independent")}
   usedIDs[g.Registry.KeyID]=true;usedKeys[string(registryKey[32:])]=true
   one,err=CoordinatedStatusBindings(config,*g.Registry)
   if err!=nil{return nil,err}
  }else{
   if g.Registry!=nil{return nil,errors.New("rename cannot use Registry lifecycle credentials")}
   one,err=RenameBindings(config)
   if err!=nil{return nil,err}
  }
  if err!=nil{return nil,err}
  for k,b:=range one{
   if _,ok:=bindings[k];ok{return nil,errors.New("duplicate school execution binding")}
   b.Requesters=g.Requesters;b.Reviewers=g.Reviewers;b.Executors=g.Executors
   bindings[k]=b
  }
 }
 return bindings,nil
}
