import _omit from "lodash/omit";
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
];
export const getInputNativeProps = (props) => {
    const nativeProps = _omit(props, INPUT_COMPONENT_PROP_NAMES);
    return nativeProps;
};
