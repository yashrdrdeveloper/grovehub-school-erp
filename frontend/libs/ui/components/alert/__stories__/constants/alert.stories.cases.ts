import { ALERT_VARIANT } from "../../constants/alert.variant";
import type { AlertVariant } from "../../constants/types/alert.variant";

export interface AlertStoryCase {
  id: string;
  title: string;
  description: string;
  variant: AlertVariant;
}

export const ALERT_STORY_CASES = [
  { id: "information", title: "Changes saved", description: "Your settings are up to date.", variant: ALERT_VARIANT.DEFAULT },
  { id: "validation", title: "Review the form", description: "One required field needs your attention.", variant: ALERT_VARIANT.DESTRUCTIVE },
] as const satisfies readonly AlertStoryCase[];
