import _defaultTo from "lodash/defaultTo";
import _find from "lodash/find";
import _get from "lodash/get";
export const getCountryPickerLabel = (input) => {
    const { options, triggerLabel, value } = input;
    const selectedOption = _find(options, { value });
    const selectedValue = _get(selectedOption, "value", value);
    return _defaultTo(triggerLabel, selectedValue);
};
