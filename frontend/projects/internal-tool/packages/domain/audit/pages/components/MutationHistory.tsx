import { useState, type FormEvent } from 'react';
import { useSearchParams } from '@Components/router';
import { Button, BUTTON_VARIANT } from '@Components/components/Button';
import { PagedRecords } from '../../../../shell/components/pagedRecords/PagedRecords';
import { formatDate } from '../../../../business/api/helpers';
import type { MutationReceipt } from '../types/audit.types';
import { buildReceiptFilters } from '../helpers/mutation.filters';

interface ScopeFilterProps {
  projectId: string;
  tenantId: string;
  operation: string;
  apply: (project: string, tenant: string, operation: string) => void;
}

function MutationFilter({ projectId, tenantId, operation, apply }: ScopeFilterProps) {
  const [project, setProject] = useState(projectId);
  const [tenant, setTenant] = useState(tenantId);
  const [kind, setKind] = useState(operation);
  const valid = buildReceiptFilters(project, tenant, kind) !== null;

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (valid) apply(project, tenant, kind);
  }

  return (
    <section className="action-card" data-testid="mutation-history-filters">
      <form className="school-filters" onSubmit={submit}>
        <label>{__('Project ID')}<input value={project} onChange={(event) => setProject(event.target.value)} maxLength={36} required data-testid="history-project-id"/></label>
        <label>{__('Tenant ID')}<input value={tenant} onChange={(event) => setTenant(event.target.value)} maxLength={36} required data-testid="history-tenant-id"/></label>
        <label>{__('Operation')}<input value={kind} onChange={(event) => setKind(event.target.value)} maxLength={128} placeholder={__('All operations')} data-testid="history-operation"/></label>
        <Button type="submit" disabled={!valid} dataTestId="history-apply">{__('Apply filters')}</Button>
        <Button type="button" variant={BUTTON_VARIANT.OUTLINE} onClick={() => { setProject(''); setTenant(''); setKind(''); apply('', '', ''); }} dataTestId="history-reset">{__('Reset')}</Button>
      </form>
      <p className="muted small">{__('Select an explicit project and tenant to search authorized mutation receipts.')}</p>
    </section>
  );
}

export function MutationHistory({ revision }: { revision: number }) {
  const [params, setParams] = useSearchParams();
  const projectId = params.get('projectId') ?? '';
  const tenantId = params.get('tenantId') ?? '';
  const operation = params.get('operation') ?? '';
  const filters = buildReceiptFilters(projectId, tenantId, operation);
  const key = JSON.stringify([projectId, tenantId, operation]);

  function apply(project: string, tenant: string, kind: string) {
    const next = buildReceiptFilters(project, tenant, kind);
    if (next) {
      setParams(next);
    } else if (!project && !tenant && !kind) {
      setParams({});
    }
  }

  return <>
    <MutationFilter key={key} projectId={projectId} tenantId={tenantId} operation={operation} apply={apply}/>
    {filters === null && <p role="status">{__('Enter valid project and tenant IDs before searching.')}</p>}
    {filters !== null && <PagedRecords<MutationReceipt> key={key} resource="mutation-receipts" filters={filters} title={__('Mutation receipts')} revision={revision} rowKey={(r) => r.executionId} columns={[
      {id:'operation',title:__('Operation'),cell:(r)=>r.operation},
      {id:'execution',title:__('Execution ID'),cell:(r)=>r.executionId},
      {id:'resource-type',title:__('Resource type'),cell:(r)=>r.resourceType},
      {id:'resource',title:__('Resource ID'),cell:(r)=>r.resourceId},
      {id:'workload',title:__('Workload ID'),cell:(r)=>r.workloadId},
      {id:'version',title:__('Previous version'),cell:(r)=>r.previousVersion},
      {id:'correlation',title:__('Correlation ID'),cell:(r)=>r.correlationId||'—'},
      {id:'occurred-at',title:__('Occurred at'),cell:(r)=>formatDate(r.occurredAt)}
    ]}/>}
  </>;
}
