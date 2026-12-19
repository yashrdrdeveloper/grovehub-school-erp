import _map from "lodash/map";
import _partial from "lodash/partial";
const createPhoneCountryAction = (onSelectCountryCode, option) => {
    return {
        id: option.countryCode,
        label: option.label,
        onSelect: _partial(onSelectCountryCode, option.countryCode),
    };
};
export const getPhoneNumberCountryActions = (options, onSelectCountryCode) => {
    const createAction = _partial(createPhoneCountryAction, onSelectCountryCode);
    return _map(options, createAction);
};
