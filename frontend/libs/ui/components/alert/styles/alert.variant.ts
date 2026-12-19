import { ALERT_VARIANT } from "../constants/alert.variant";
import type { AlertVariant } from "../constants/types/alert.variant";

export const ALERT_DEFAULT_CLASSES = "bg-card text-card-foreground";

export const ALERT_DESTRUCTIVE_CLASSES = "bg-card text-destructive *:data-[slot=alert-description]:text-destructive/90 *:[svg]:text-current";

export const ALERT_VARIANT_CLASSES = {
  [ALERT_VARIANT.DEFAULT]: ALERT_DEFAULT_CLASSES,
  [ALERT_VARIANT.DESTRUCTIVE]: ALERT_DESTRUCTIVE_CLASSES,
} satisfies Record<AlertVariant, string>;
