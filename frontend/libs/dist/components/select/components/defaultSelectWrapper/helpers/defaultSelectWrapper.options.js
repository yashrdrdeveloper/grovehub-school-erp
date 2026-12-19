import _isUndefined from "lodash/isUndefined";
import { mapSelectDataToOptions } from "../../../helpers/select.options";
export const getDefaultSelectOptions = (source) => {
    const { data, fieldOptionMapper, options } = source;
    if (!_isUndefined(options)) {
        return options;
    }
    if (_isUndefined(data) || _isUndefined(fieldOptionMapper)) {
        return [];
    }
    return mapSelectDataToOptions(data, fieldOptionMapper);
};
