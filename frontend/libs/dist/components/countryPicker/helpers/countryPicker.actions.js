import _map from "lodash/map";
import _partial from "lodash/partial";
export const getCountryPickerActions = (options, onValueChange) => {
    const createAction = _partial(getCountryPickerAction, onValueChange);
    return _map(options, createAction);
};
const getCountryPickerAction = (onValueChange, option) => {
    const onSelect = () => onValueChange(option.value);
    const action = { id: option.value, label: option.label, onSelect };
    return action;
};
