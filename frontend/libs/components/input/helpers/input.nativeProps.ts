import _omit from "lodash/omit";
import type { GetInputNativeProps } from "./types/input.nativeProps";

const INPUT_COMPONENT_PROP_NAMES = [
  "clearable",
  "copyEnabled",
  "copyValue",
  "currency",
  "debounceMs",
  "defaultValue",
  "formatOptions",
  "isDebounced",
  "invalid",
  "maxDate",
  "minDate",
  "onClear",
  "onDebouncedValueChange",
  "onValueChange",
  "prefix",
  "size",
  "suffix",
  "type",
  "value",
] as const;

export const getInputNativeProps: GetInputNativeProps = (props) => {
  const nativeProps = _omit(props, INPUT_COMPONENT_PROP_NAMES);

  return nativeProps as unknown as ReturnType<GetInputNativeProps>;
};
