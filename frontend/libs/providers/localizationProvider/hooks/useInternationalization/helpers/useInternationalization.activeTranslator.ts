import type { SetActiveTranslator, Translate } from "../types/translate";

let activeTranslator: Translate | null = null;

export const setActiveTranslator: SetActiveTranslator = (translate) => {
  activeTranslator = translate;
};

export const getActiveTranslator = (): Translate => {
  if (activeTranslator === null) throw new Error("__ must be used within LibraryProvider.");
  return activeTranslator;
};
