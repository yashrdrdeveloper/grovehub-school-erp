import _includes from "lodash/includes";
import _startsWith from "lodash/startsWith";
import { INPUT_MODALITY_KEYBOARD_KEYS } from "../constants/useInputModality.keyboardKeys";
import type { IsInputModalityKeyboardKey } from "./types/useInputModality.isKeyboardKey";

export const isInputModalityKeyboardKey: IsInputModalityKeyboardKey = (key) => {
  return _includes(INPUT_MODALITY_KEYBOARD_KEYS, key) || _startsWith(key, "Arrow");
};
