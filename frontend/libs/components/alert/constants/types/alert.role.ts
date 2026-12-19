import type { ALERT_ROLE } from "../alert.role";

export type AlertRole = (typeof ALERT_ROLE)[keyof typeof ALERT_ROLE];
