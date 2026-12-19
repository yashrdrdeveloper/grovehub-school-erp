import * as React from "react"
import { cn } from "../../../../helpers/cn"
import { INPUT_BASE_CLASSES } from "./styles/inputBase.classes"

function Input({ className, type, ...props }: React.ComponentProps<"input">) {
  return (
    <input
      type={type}
      data-slot="input"
      className={cn(INPUT_BASE_CLASSES, className)}
      {...props}
    />
  )
}

export { Input }
