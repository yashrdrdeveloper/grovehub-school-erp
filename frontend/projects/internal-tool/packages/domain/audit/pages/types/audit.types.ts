export interface ProjectActivity {
  projectId: string;
  workloadId: string;
  correlationId?: string;
  eventId: string;
  actorId: string;
  resourceId: string;
  operation: string;
  occurredAt: string;
}
export interface DeliverySummary {
  enabled: boolean;
  health: 'DISABLED' | 'HEALTHY' | 'DEGRADED';
  rejectedLast24Hours: number;
  limitedLast24Hours: number;
  pending: number;
  blocked: number;
  delivered: number;
  oldestPendingAt: string | null;
  lastDeliveredAt: string | null;
}
export interface BlockedEvent {
  eventId: string;
  actorId: string;
  resourceId: string;
  action: string;
  attempts: number;
  blockedAt: string;
}

export interface MutationReceipt {
  operation: string;
  executionId: string;
  projectId: string;
  tenantId: string;
  workloadId: string;
  resourceType: string;
  resourceId: string;
  previousVersion: string;
  correlationId?: string;
  occurredAt: string;
}
