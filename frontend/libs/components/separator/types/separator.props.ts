import type React from "react";
import type * as SeparatorPrimitive from "@radix-ui/react-separator";
import type { SeparatorOrientation } from "../constants/types/separator.orientation";

export type SeparatorProps = Omit<
  React.ComponentProps<typeof SeparatorPrimitive.Root>,
  "orientation"
> & {
  orientation?: SeparatorOrientation;
};
