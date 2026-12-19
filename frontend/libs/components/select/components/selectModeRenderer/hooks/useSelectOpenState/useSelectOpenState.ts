import { useState } from "react";
import type { UseSelectOpenState } from "./types/useSelectOpenState.props";

export const useSelectOpenState: UseSelectOpenState = (notifyOpenChange) => {
  const [open, setOpen] = useState(false);
  const onOpenChange = (nextOpen: boolean): void => {
    setOpen(nextOpen);
    notifyOpenChange?.(nextOpen);
  };

  return { open, onOpenChange };
};
