import { cva } from "class-variance-authority";
import { ALERT_VARIANT } from "../constants/alert.variant";
import { ALERT_BASE_CLASSES } from "./alert.general";
import { ALERT_VARIANT_CLASSES } from "./alert.variant";
export const ALERT_STYLES = cva(ALERT_BASE_CLASSES, {
    variants: { variant: ALERT_VARIANT_CLASSES },
    defaultVariants: { variant: ALERT_VARIANT.DEFAULT },
});
