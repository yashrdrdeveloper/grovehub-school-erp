import _map from "lodash/map";
const mapPhoneCountryOption = (option) => {
    return { label: option.label, value: option.countryCode };
};
export const mapPhoneCountryOptions = (options) => {
    return _map(options, mapPhoneCountryOption);
};
