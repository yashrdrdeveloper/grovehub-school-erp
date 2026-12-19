import { ALERT_ROLE } from "./alert.role";
import { ALERT_VARIANT } from "./alert.variant";
export const ALERT_ROLE_BY_VARIANT = {
    [ALERT_VARIANT.DEFAULT]: ALERT_ROLE.STATUS,
    [ALERT_VARIANT.DESTRUCTIVE]: ALERT_ROLE.ALERT,
};
