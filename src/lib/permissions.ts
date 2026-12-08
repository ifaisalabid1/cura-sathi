import { createAccessControl } from "better-auth/plugins/access";
import { adminAc, defaultStatements } from "better-auth/plugins/admin/access";

/**
 * Every action staff can take, by resource. `user` and `session` come from
 * better-auth's admin plugin; the rest are Bondhu Care resources.
 */
const statements = {
  ...defaultStatements,
  catalogue: ["create", "update", "publish", "delete"],
  content: ["create", "update", "publish", "delete"],
  enquiry: ["read", "update", "assign", "delete"],
  media: ["upload", "delete"],
  redirect: ["manage"],
  auditLog: ["read"]
} as const;

export const ac = createAccessControl(statements);

export const roles = {
  /** Full access, including staff accounts. */
  admin: ac.newRole({
    ...adminAc.statements,
    catalogue: ["create", "update", "publish", "delete"],
    content: ["create", "update", "publish", "delete"],
    enquiry: ["read", "update", "assign", "delete"],
    media: ["upload", "delete"],
    redirect: ["manage"],
    auditLog: ["read"]
  }),
  /** Writes hospital, doctor, treatment and blog content. No access to patient data. */
  editor: ac.newRole({
    catalogue: ["create", "update", "publish"],
    content: ["create", "update", "publish"],
    media: ["upload"],
    redirect: ["manage"]
  }),
  /** Handles patient enquiries. Read-only on public content. */
  case_manager: ac.newRole({
    enquiry: ["read", "update"],
    media: ["upload"]
  })
};

export type StaffRole = keyof typeof roles;
export type Permissions = Parameters<(typeof roles)[StaffRole]["authorize"]>[0];

export const STAFF_ROLES = Object.keys(roles) as [StaffRole, ...StaffRole[]];

export const ROLE_LABELS: Record<StaffRole, string> = {
  admin: "Admin",
  editor: "Editor",
  case_manager: "Case manager"
};

/** What each role can do, shown where an admin chooses one. */
export const ROLE_DESCRIPTIONS: Record<StaffRole, string> = {
  admin: "Everything, including staff accounts and the audit log.",
  editor: "Website content: hospitals, doctors, treatments, the blog and more. No patient data.",
  case_manager: "Patient enquiries. Can't change the website."
};

export function isStaffRole(role: string | null | undefined): role is StaffRole {
  return role != null && Object.hasOwn(roles, role);
}

/** Whether a role may perform every listed action, e.g. `can(role, { enquiry: ["read"] })`. */
export function can(role: string | null | undefined, permissions: Permissions): boolean {
  return isStaffRole(role) && roles[role].authorize(permissions).success;
}
