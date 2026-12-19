import type { ALERT_VARIANT } from "../alert.variant";

export type AlertVariant = (typeof ALERT_VARIANT)[keyof typeof ALERT_VARIANT];
