import { jsx as _jsx } from "react/jsx-runtime";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _toString from "lodash/toString";
import { SELECT_FORM_VALUE_INPUT_TYPE } from "../../../constants/select.accessibility";
export const renderSelectFormValueItem = (name, value, index) => {
    const formValue = _toString(value);
    const key = `${name}-${index}`;
    return (_jsx("input", { name: name, type: SELECT_FORM_VALUE_INPUT_TYPE, value: formValue }, key));
};
export const renderSelectFormValueItems = (name, values) => {
    const renderItem = _partial(renderSelectFormValueItem, name);
    return _map(values, renderItem);
};
