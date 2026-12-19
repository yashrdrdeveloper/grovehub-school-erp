import { cva } from "class-variance-authority";
import { BUTTON_BASE_SIZE } from "../../../constants/button.baseSize";
import { BUTTON_BASE_VARIANT } from "../../../constants/button.baseVariant";

export const BUTTON_BASE_STYLES = cva(
  "group/button inline-flex shrink-0 items-center justify-center rounded-md border border-transparent bg-clip-padding text-xs/relaxed font-medium whitespace-nowrap transition-all outline-none select-none focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 active:not-aria-[haspopup]:translate-y-px disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-2 aria-invalid:ring-destructive/20 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        [BUTTON_BASE_VARIANT.DEFAULT]:
          "bg-primary text-primary-foreground hover:bg-primary/80",
        [BUTTON_BASE_VARIANT.OUTLINE]:
          "border-border hover:bg-input/50 hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground dark:bg-input/30",
        [BUTTON_BASE_VARIANT.SECONDARY]:
          "bg-secondary text-secondary-foreground hover:bg-[color-mix(in_oklch,var(--secondary),var(--foreground)_5%)] aria-expanded:bg-secondary aria-expanded:text-secondary-foreground",
        [BUTTON_BASE_VARIANT.GHOST]:
          "hover:bg-muted hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground dark:hover:bg-muted/50",
        [BUTTON_BASE_VARIANT.DESTRUCTIVE]:
          "bg-destructive/10 text-destructive hover:bg-destructive/20 focus-visible:border-destructive/40 focus-visible:ring-destructive/20 dark:bg-destructive/20 dark:hover:bg-destructive/30 dark:focus-visible:ring-destructive/40",
        [BUTTON_BASE_VARIANT.LINK]:
          "text-primary underline-offset-4 hover:underline",
      },
      size: {
        [BUTTON_BASE_SIZE.DEFAULT]:
          "gap-1 px-2 text-xs/relaxed has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3.5",
        [BUTTON_BASE_SIZE.EXTRA_SMALL]:
          "h-5 gap-1 rounded-sm px-2 text-[0.625rem] has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-2.5",
        [BUTTON_BASE_SIZE.SMALL]:
          "gap-1 px-2 text-xs/relaxed has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3",
        [BUTTON_BASE_SIZE.LARGE]:
          "gap-1 px-2.5 text-xs/relaxed has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2 [&_svg:not([class*='size-'])]:size-4",
        [BUTTON_BASE_SIZE.ICON]: "[&_svg:not([class*='size-'])]:size-3.5",
        [BUTTON_BASE_SIZE.ICON_EXTRA_SMALL]:
          "rounded-sm [&_svg:not([class*='size-'])]:size-2.5",
        [BUTTON_BASE_SIZE.ICON_SMALL]: "[&_svg:not([class*='size-'])]:size-3",
        [BUTTON_BASE_SIZE.ICON_LARGE]: "[&_svg:not([class*='size-'])]:size-4",
      },
    },
    defaultVariants: {
      variant: BUTTON_BASE_VARIANT.DEFAULT,
      size: BUTTON_BASE_SIZE.DEFAULT,
    },
  },
);
