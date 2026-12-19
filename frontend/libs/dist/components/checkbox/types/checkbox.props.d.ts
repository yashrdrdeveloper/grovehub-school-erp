import type React from "react";
import type * as CheckboxPrimitive from "@radix-ui/react-checkbox";
import type { CheckboxVariant } from "../constants/types/checkbox.variant";
export type CheckboxProps = React.ComponentProps<typeof CheckboxPrimitive.Root> & {
    variant?: CheckboxVariant | undefined;
};
