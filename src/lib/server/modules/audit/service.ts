import { isDeepStrictEqual } from "node:util";
import { z } from "zod";
import { AUDIT_ENTITY_TYPES } from "#lib/audit.ts";
import type { Executor } from "#lib/server/db/index.ts";
import { authorize, type Actor } from "#lib/server/modules/shared/actor.ts";
import { clearAuditChanges, insertAuditLog, listAuditLog } from "./repository.ts";

export type Changes = Record<string, { from: unknown; to: unknown }>;

/** Columns that never change, change on every write, or are derived from others. */
const UNTRACKED = new Set(["id", "createdAt", "updatedAt", "search", "contentHtml"]);

/** Long documents: the log notes that they were added, edited or removed, not their text. */
const SUMMARISED = new Set(["content"]);

const summary = (value: unknown) => (value === null ? null : "(rich text)");

/**
 * The fields that differ between two versions of a record. Pass `{}` as `before`
 * for a new record, or as `after` for a deleted one.
 */
export function changesBetween(
  before: Record<string, unknown>,
  after: Record<string, unknown>
): Changes {
  const changes: Changes = {};

  for (const key of new Set([...Object.keys(before), ...Object.keys(after)])) {
    if (UNTRACKED.has(key)) continue;

    const from = before[key] ?? null;
    const to = after[key] ?? null;
    if (isDeepStrictEqual(from, to)) continue;

    changes[key] = SUMMARISED.has(key) ? { from: summary(from), to: summary(to) } : { from, to };
  }

  return changes;
}

/**
 * Records who changed what. Pass the transaction that made the change, so the
 * entry is saved only if the change is.
 */
export async function recordAudit(
  executor: Executor,
  actor: Actor,
  entry: { action: string; entityType: string; entityId: string; changes?: Changes }
): Promise<void> {
  await insertAuditLog({ actorId: actor.id, ipAddress: actor.ipAddress, ...entry }, executor);
}

/**
 * Removes personal data an entity's audit entries may hold (e.g. a corrected phone
 * number), for erasure requests. The entries themselves stay.
 */
export async function redactAudit(
  executor: Executor,
  entityType: string,
  entityId: string
): Promise<void> {
  await clearAuditChanges(entityType, entityId, executor);
}

/** Audit log filters from the URL. Bad values fall back to defaults instead of erroring. */
const auditQuery = z.object({
  type: z.enum(AUDIT_ENTITY_TYPES).optional().catch(undefined),
  page: z.coerce.number<string>().int().min(1).max(10_000).catch(1)
});

export type AuditQuery = z.output<typeof auditQuery>;

/** Reads `?type=…&page=…`. */
export function parseAuditQuery(url: URL): AuditQuery {
  return auditQuery.parse(Object.fromEntries(url.searchParams));
}

export function getAuditLog(actor: Actor, query: AuditQuery) {
  authorize(actor, { auditLog: ["read"] });
  return listAuditLog(query);
}
