import { ALERT_ROLE } from "./alert.role";
import { ALERT_VARIANT } from "./alert.variant";
import type { AlertRole } from "./types/alert.role";
import type { AlertVariant } from "./types/alert.variant";

export const ALERT_ROLE_BY_VARIANT: Record<AlertVariant, AlertRole> = {
  [ALERT_VARIANT.DEFAULT]: ALERT_ROLE.STATUS,
  [ALERT_VARIANT.DESTRUCTIVE]: ALERT_ROLE.ALERT,
};
