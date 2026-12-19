import _compact from "lodash/compact";
import _find from "lodash/find";
import _isEqual from "lodash/isEqual";
import _join from "lodash/join";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _isUndefined from "lodash/isUndefined";
import { SELECT_VALUE_SEPARATOR } from "../../../constants/select.text";
export const getMultiSelectLabels = (options, selectedValues) => {
    const getLabelForValue = _partial((findSelectOptionLabel), options);
    const labels = _map(selectedValues, getLabelForValue);
    const selectedLabels = _compact(labels);
    return _join(selectedLabels, SELECT_VALUE_SEPARATOR);
};
const findSelectOptionLabel = (options, value) => {
    const matchesValue = _partial((selectOptionMatchesValue), value);
    const selectedOption = _find(options, matchesValue);
    if (_isUndefined(selectedOption)) {
        return undefined;
    }
    const { label } = selectedOption;
    return label;
};
const selectOptionMatchesValue = (value, option) => {
    const { value: optionValue } = option;
    return _isEqual(value, optionValue);
};
