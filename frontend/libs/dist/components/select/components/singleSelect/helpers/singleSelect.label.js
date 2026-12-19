import _find from "lodash/find";
import _isEqual from "lodash/isEqual";
import _isUndefined from "lodash/isUndefined";
import _partial from "lodash/partial";
import { SELECT_EMPTY_DISPLAY_VALUE } from "../../../constants/select.text";
export const getSingleSelectLabel = (options, value) => {
    const matchesValue = _partial((selectOptionMatchesValue), value);
    const selectedOption = _find(options, matchesValue);
    if (_isUndefined(selectedOption)) {
        return SELECT_EMPTY_DISPLAY_VALUE;
    }
    return selectedOption.label;
};
const selectOptionMatchesValue = (value, option) => {
    const { value: optionValue } = option;
    return _isEqual(value, optionValue);
};
