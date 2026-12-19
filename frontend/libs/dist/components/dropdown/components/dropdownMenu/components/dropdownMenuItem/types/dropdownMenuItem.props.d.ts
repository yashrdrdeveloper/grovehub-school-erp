import type React from "react";
import type * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
type PrimitiveProps = React.ComponentProps<typeof DropdownMenuPrimitive.Item>;
export type DropdownMenuItemProps = PrimitiveProps & {
    inset?: boolean;
    variant?: "default" | "destructive";
};
export {};
