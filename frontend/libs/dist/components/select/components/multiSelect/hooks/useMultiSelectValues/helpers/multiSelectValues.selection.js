import _concat from "lodash/concat";
import _isEqual from "lodash/isEqual";
import _partial from "lodash/partial";
import _reject from "lodash/reject";
import _some from "lodash/some";
export const isMultiSelectValueSelected = (values, value) => {
    const matchesValue = _partial(_isEqual, value);
    return _some(values, matchesValue);
};
export const getMultiSelectNextValues = (values, value, selected) => {
    if (selected) {
        return removeMultiSelectValue(values, value);
    }
    return _concat(values, value);
};
const removeMultiSelectValue = (values, value) => {
    const matchesValue = _partial(_isEqual, value);
    return _reject(values, matchesValue);
};
