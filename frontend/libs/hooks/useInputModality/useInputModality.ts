import { useEffect, useState } from "react";
import { isInputModalityKeyboardKey } from "./helpers/useInputModality.isKeyboardKey";
import type { InputModality, UseInputModality } from "./types/useInputModality";

export const useInputModality: UseInputModality = () => {
  const [modality, setModality] = useState<InputModality>("pointer");
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent): void => {
      if (isInputModalityKeyboardKey(event.key)) setModality("keyboard");
    };
    const onPointerDown = (): void => setModality("pointer");
    window.addEventListener("keydown", onKeyDown, true);
    window.addEventListener("pointerdown", onPointerDown, true);
    return () => {
      window.removeEventListener("keydown", onKeyDown, true);
      window.removeEventListener("pointerdown", onPointerDown, true);
    };
  }, []);
  return modality;
};
