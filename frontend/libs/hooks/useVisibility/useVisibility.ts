import { useCallback, useState } from "react";
import type { UseVisibility } from "./types/useVisibility";

export const useVisibility: UseVisibility = (initialVisibility = false) => {
  const [isVisible, setIsVisible] = useState(initialVisibility);

  const show = useCallback(() => setIsVisible(true), []);
  const hide = useCallback(() => setIsVisible(false), []);

  return [isVisible, show, hide] as const;
};
