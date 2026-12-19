import type React from "react";
import type * as DropdownMenuPrimitive from "@radix-ui/react-dropdown-menu";
type PrimitiveProps = React.ComponentProps<typeof DropdownMenuPrimitive.CheckboxItem>;
export type DropdownMenuCheckboxItemProps = PrimitiveProps & {
    inset?: boolean;
};
export {};
