import { sql } from "drizzle-orm";
import {
  check,
  index,
  inet,
  integer,
  jsonb,
  pgTable,
  smallint,
  text,
  timestamp
} from "drizzle-orm/pg-core";
import { id, timestamps } from "../columns.ts";
import { user } from "./auth.ts";

/** Permanent redirects so old URLs keep their search ranking when a slug changes. */
export const redirect = pgTable(
  "redirect",
  {
    id: id(),
    fromPath: text().notNull().unique(),
    toPath: text().notNull(),
    statusCode: smallint().notNull().default(301),
    hits: integer().notNull().default(0),
    lastHitAt: timestamp({ withTimezone: true }),
    ...timestamps
  },
  (t) => [
    check("redirect_from_path", sql`${t.fromPath} ~ '^/'`),
    check("redirect_not_self", sql`${t.fromPath} <> ${t.toPath}`),
    check("redirect_status_code", sql`${t.statusCode} in (301, 302, 307, 308)`)
  ]
);

/** Append-only record of admin changes: who did what, to which record, and when. */
export const auditLog = pgTable(
  "audit_log",
  {
    id: id(),
    actorId: text().references(() => user.id, { onDelete: "set null" }),
    /** e.g. `hospital.update`, `enquiry.status_change`. */
    action: text().notNull(),
    entityType: text().notNull(),
    entityId: text().notNull(),
    changes: jsonb().$type<Record<string, { from: unknown; to: unknown }>>(),
    ipAddress: inet(),
    createdAt: timestamps.createdAt
  },
  (t) => [
    index("audit_log_entity_idx").on(t.entityType, t.entityId, t.createdAt.desc()),
    index("audit_log_actor_idx").on(t.actorId, t.createdAt.desc())
  ]
);
