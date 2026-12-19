"use client"

import * as React from "react"
import { cn } from "../../../../helpers/cn"
import * as SeparatorPrimitive from "@radix-ui/react-separator"
import { SEPARATOR_BASE_CLASSES } from "./styles/separatorBase.classes"

function Separator({
  className,
  orientation = "horizontal",
  decorative = true,
  ...props
}: React.ComponentProps<typeof SeparatorPrimitive.Root>) {
  return (
    <SeparatorPrimitive.Root
      data-slot="separator"
      decorative={decorative}
      orientation={orientation}
      className={cn(SEPARATOR_BASE_CLASSES, className)}
      {...props}
    />
  )
}

export { Separator }
