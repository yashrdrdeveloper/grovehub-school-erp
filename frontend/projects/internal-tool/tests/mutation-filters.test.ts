import { test } from 'node:test';
import assert from 'node:assert/strict';
import { buildReceiptFilters } from '../packages/domain/audit/pages/helpers/mutation.filters.ts';

const project='e93696cc-15f0-4e06-9577-0d5cfc2a83c8';
const tenant='e93696cc-15f0-4e06-9577-0d5cfc2a83c9';

test('mutation filters preserve both explicit scope identifiers',()=>{
  assert.deepEqual(buildReceiptFilters(project,tenant,'DISABLE'),{projectId:project,tenantId:tenant,operation:'DISABLE'});
  assert.deepEqual(buildReceiptFilters(project,tenant,''),{projectId:project,tenantId:tenant});
  assert.deepEqual(buildReceiptFilters(project,tenant,'UPDATE'),{projectId:project,tenantId:tenant,operation:'UPDATE'});
});
test('missing or invalid scope never broadens the search',()=>{
  for(const value of ['', 'invalid',project.toUpperCase(),'00000000-0000-0000-0000-000000000000']){
    assert.equal(buildReceiptFilters(value,tenant,''),null);
    assert.equal(buildReceiptFilters(project,value,''),null);
  }
  assert.equal(buildReceiptFilters(project,tenant,'bad\n'),null);
});
