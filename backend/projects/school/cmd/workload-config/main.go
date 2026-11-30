// Command workload-config creates local development credentials. It never
// prints private keys and refuses to overwrite an existing configuration.
package main
import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/hex"
 "grovehub/libs/core/utils"
 "fmt"
 "log"
 "os"
 "path/filepath"
)
func run(dir, project, tenant string)error{
 if utils.ValidateUUID(project)!=nil || utils.ValidateUUID(tenant)!=nil {return fmt.Errorf("existing project and tenant UUIDs required") }
 if err:=os.Mkdir(dir,0700);err!=nil{return err}
 auditPub,auditPriv,err:=ed25519.GenerateKey(rand.Reader);if err!=nil{return err}
 const auditID="school-audit-dev"
 school:="PLATFORM_ORIGIN=http://127.0.0.1:8080\nSCHOOL_ALLOWED_ORIGIN=http://127.0.0.1:4173\nSCHOOL_AUDIT_WORKLOAD_AUDIENCE=platform\nSCHOOL_AUDIT_WORKLOAD_ISSUER="+auditID+"\nSCHOOL_AUDIT_WORKLOAD_SUBJECT="+auditID+"\nSCHOOL_AUDIT_WORKLOAD_KEY_ID="+auditID+"\nSCHOOL_AUDIT_WORKLOAD_PRIVATE_KEY="+base64.RawURLEncoding.EncodeToString(auditPriv)+"\n"
 identityPub,identityPriv,err:=ed25519.GenerateKey(rand.Reader)
 if err!=nil{return err}
 const identityID="school-identity-dev"
 school+="SCHOOL_PLATFORM_PROJECT_ID="+project+"\nSCHOOL_IDENTITY_WORKLOAD_AUDIENCE=platform\nSCHOOL_IDENTITY_WORKLOAD_ISSUER=school-identity-dev\nSCHOOL_IDENTITY_WORKLOAD_SUBJECT=school-identity-dev\nSCHOOL_IDENTITY_WORKLOAD_KEY_ID="+identityID+"\nSCHOOL_IDENTITY_WORKLOAD_PRIVATE_KEY="+base64.RawURLEncoding.EncodeToString(identityPriv)+"\n"
 integrationPub,integrationPriv,err:=ed25519.GenerateKey(rand.Reader)
 if err!=nil{return err}
 const integrationID="school-integration-dev"
 school+="SCHOOL_INTEGRATION_WORKLOAD_AUDIENCE=platform\nSCHOOL_INTEGRATION_WORKLOAD_ISSUER="+integrationID+"\nSCHOOL_INTEGRATION_WORKLOAD_SUBJECT="+integrationID+"\nSCHOOL_INTEGRATION_WORKLOAD_KEY_ID="+integrationID+"\nSCHOOL_INTEGRATION_WORKLOAD_PRIVATE_KEY="+base64.RawURLEncoding.EncodeToString(integrationPriv)+"\n"
 if err:=os.WriteFile(filepath.Join(dir,"school.env"),[]byte(school),0600);err!=nil{return err}
 if err:=os.WriteFile(filepath.Join(dir,"identity-grants.sql"),[]byte(identityGrants(project,tenant,hex.EncodeToString(identityPub))),0600);err!=nil{return err}
 if err:=os.WriteFile(filepath.Join(dir,"integration-grants.sql"),[]byte(integrationGrants(project,tenant,hex.EncodeToString(integrationPub))),0600);err!=nil{return err}
 return os.WriteFile(filepath.Join(dir,"audit-grants.sql"),[]byte(auditGrants(project,tenant,hex.EncodeToString(auditPub))),0600)
}
func main(){if len(os.Args)!=4{log.Fatal("usage: workload-config NEW_DIRECTORY PROJECT_UUID TENANT_UUID")};if err:=run(os.Args[1],os.Args[2],os.Args[3]);err!=nil{log.Fatal(err)};fmt.Println("Development configuration created in",os.Args[1])}

 // identityGrants produces a reviewable, one-time transaction containing only
 // public material and explicit grants for an existing development tenant.
 func identityGrants(project,tenant,publicHex string)string{
  return fmt.Sprintf(`BEGIN;
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM registry.tenants t JOIN registry.projects p ON p.project_id=t.project_id WHERE p.project_id='%s' AND t.tenant_id='%s' AND p.status='ACTIVE' AND t.status='ACTIVE') THEN
  RAISE EXCEPTION 'active project and tenant required';
 END IF;
END $$;
INSERT INTO registry.workloads(workload_id,project_id,issuer,subject,status)
VALUES(gen_random_uuid(),'%s','school-identity-dev','school-identity-dev','ACTIVE');
INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until)
SELECT 'school-identity-dev',workload_id,decode('%s','hex'),now(),now()+interval '30 days'
FROM registry.workloads WHERE issuer='school-identity-dev' AND subject='school-identity-dev';
INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,scope,capability)
SELECT gen_random_uuid(),w.workload_id,w.project_id,'PROJECT',c.capability
FROM registry.workloads w CROSS JOIN unnest(ARRAY['identity.auth.login', 'identity.auth.forgot', 'identity.auth.refresh', 'identity.auth.recovery.validate', 'identity.auth.invitation.validate', 'identity.auth.recovery.exchange', 'identity.auth.invitation.exchange', 'identity.auth.reset.status', 'identity.auth.reset', 'identity.auth.setup.status', 'identity.auth.setup', 'identity.auth.session.resolve']) AS c(capability)
WHERE w.issuer='school-identity-dev' AND w.subject='school-identity-dev';
INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,allow_delegation)
SELECT gen_random_uuid(),w.workload_id,w.project_id,'%s','TENANT',c.capability,true
FROM registry.workloads w CROSS JOIN unnest(ARRAY['identity.auth.logout', 'identity.auth.logout.all', 'identity.auth.change.password', 'identity.auth.reauthenticate', 'identity.auth.sessions', 'identity.auth.sessions.revoke', 'identity.auth.me', 'identity.accounts.create', 'identity.accounts.search', 'identity.accounts.roles', 'identity.accounts.get', 'identity.accounts.person', 'identity.accounts.update', 'identity.accounts.suspend', 'identity.accounts.activate', 'identity.accounts.deactivate', 'identity.accounts.resend', 'identity.accountroles.get', 'identity.accountroles.preview', 'identity.approvals.history', 'identity.approvals.inbox', 'identity.approvals.count', 'identity.approvals.get', 'identity.approvals.lifecycle', 'identity.approvals.permissions', 'identity.approvals.assignments', 'identity.approvals.approve', 'identity.approvals.reject', 'identity.approvals.cancel', 'identity.approvals.execute', 'identity.capabilities.me', 'identity.capabilities.permissions', 'identity.roles.create', 'identity.roles.update', 'identity.roles.search', 'identity.roles.get', 'identity.roles.permissions', 'identity.roles.preview']) AS c(capability)
WHERE w.issuer='school-identity-dev' AND w.subject='school-identity-dev';
COMMIT;
`,project,tenant,project,publicHex,tenant)
 }

 // integrationGrants provisions only the explicit project callback and delegated
 // tenant capabilities. It does not grant the independent Platform catalog.
 func integrationGrants(project,tenant,publicHex string)string{
  return fmt.Sprintf(`BEGIN;
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM registry.tenants t JOIN registry.projects p ON p.project_id=t.project_id WHERE p.project_id='%s' AND t.tenant_id='%s' AND p.status='ACTIVE' AND t.status='ACTIVE') THEN
  RAISE EXCEPTION 'active project and tenant required';
 END IF;
END $$;
INSERT INTO registry.workloads(workload_id,project_id,issuer,subject,status)
VALUES(gen_random_uuid(),'%s','school-integration-dev','school-integration-dev','ACTIVE');
INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until)
SELECT 'school-integration-dev',workload_id,decode('%s','hex'),now(),now()+interval '30 days'
FROM registry.workloads WHERE issuer='school-integration-dev' AND subject='school-integration-dev' AND project_id='%s';
INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,scope,capability)
SELECT gen_random_uuid(),w.workload_id,w.project_id,'PROJECT','integration.oauth.callback'
FROM registry.workloads w WHERE w.issuer='school-integration-dev' AND w.subject='school-integration-dev' AND w.project_id='%s';
INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,allow_delegation)
SELECT gen_random_uuid(),w.workload_id,w.project_id,'%s','TENANT',c.capability,true
FROM registry.workloads w CROSS JOIN unnest(ARRAY['integration.action','integration.create','integration.disconnect','integration.get','integration.list','integration.oauth.start','integration.provider','integration.providers','integration.systemmail','integration.test','integration.tests','integration.watch']) AS c(capability)
WHERE w.issuer='school-integration-dev' AND w.subject='school-integration-dev' AND w.project_id='%s';
COMMIT;
`,project,tenant,project,publicHex,project,project,tenant,project)
 }

func auditGrants(project,tenant,publicHex string)string{
 return fmt.Sprintf(`BEGIN;
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM registry.tenants t JOIN registry.projects p ON p.project_id=t.project_id WHERE p.project_id='%s' AND t.tenant_id='%s' AND p.status='ACTIVE' AND t.status='ACTIVE') THEN
  RAISE EXCEPTION 'active project and tenant required';
 END IF;
END $$;
INSERT INTO registry.workloads(workload_id,project_id,issuer,subject,status)
VALUES(gen_random_uuid(),'%s','school-audit-dev','school-audit-dev','ACTIVE');
INSERT INTO registry.workload_keys(key_id,workload_id,public_key,valid_from,valid_until)
SELECT 'school-audit-dev',workload_id,decode('%s','hex'),now(),now()+interval '30 days'
FROM registry.workloads WHERE issuer='school-audit-dev' AND subject='school-audit-dev' AND project_id='%s';
INSERT INTO registry.workload_grants(grant_id,workload_id,target_project_id,target_tenant_id,scope,capability,allow_delegation)
SELECT gen_random_uuid(),w.workload_id,w.project_id,'%s','TENANT','audit.search',true
FROM registry.workloads w WHERE w.issuer='school-audit-dev' AND w.subject='school-audit-dev' AND w.project_id='%s';
COMMIT;
`,project,tenant,project,publicHex,project,tenant,project)
}
