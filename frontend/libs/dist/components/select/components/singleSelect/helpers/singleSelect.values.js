import _castArray from "lodash/castArray";
import _isUndefined from "lodash/isUndefined";
export const getSingleSelectValues = (value) => {
    if (_isUndefined(value)) {
        return [];
    }
    return _castArray(value);
};
