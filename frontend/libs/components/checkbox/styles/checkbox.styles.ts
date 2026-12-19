import { cva } from "class-variance-authority";
import { CHECKBOX_VARIANT } from "../constants/checkbox.variant";

export const CHECKBOX_STYLES = cva(
  "group/checkbox relative inline-flex shrink-0 items-center justify-center border border-input bg-background text-primary outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring/40 disabled:pointer-events-none disabled:opacity-50 data-[state=checked]:border-primary data-[state=checked]:bg-primary data-[state=checked]:text-primary-foreground",
  {
    variants: {
      variant: {
        [CHECKBOX_VARIANT.DEFAULT]: "size-4 rounded-sm",
        [CHECKBOX_VARIANT.ITEM]:
          "relative h-auto min-h-11 w-full justify-start gap-3 rounded-none border-0 border-b border-border/70 bg-transparent py-2 pl-10 pr-3 text-left last:border-b-0 data-[state=checked]:!border-border/70 data-[state=checked]:bg-transparent data-[state=checked]:text-foreground hover:bg-muted/50",
      },
    },
    defaultVariants: { variant: CHECKBOX_VARIANT.DEFAULT },
  },
);

export const CHECKBOX_INDICATOR_CLASSES =
  "inline-flex shrink-0 items-center justify-center";

export const CHECKBOX_ITEM_INDICATOR_CLASSES =
  "absolute left-3 top-1/2 inline-flex size-[18px] -translate-y-1/2 items-center justify-center text-primary-foreground";

export const CHECKBOX_ITEM_BOX_CLASSES =
  "pointer-events-none absolute left-3 top-1/2 size-[18px] -translate-y-1/2 rounded-[2px] border-2 border-muted-foreground/70 bg-background transition-colors group-data-[state=checked]/checkbox:border-primary group-data-[state=checked]/checkbox:bg-primary";

export const CHECKBOX_INDICATOR_CLASS_BY_VARIANT = {
  [CHECKBOX_VARIANT.DEFAULT]: CHECKBOX_INDICATOR_CLASSES,
  [CHECKBOX_VARIANT.ITEM]: CHECKBOX_ITEM_INDICATOR_CLASSES,
} as const;
