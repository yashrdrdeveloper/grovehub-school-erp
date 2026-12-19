import { Fragment as _Fragment, jsx as _jsx } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import { renderSelectFormValueItems } from "./helpers/selectFormValue.components";
export const SelectFormValue = (props) => {
    const { name, values } = props;
    if (_isUndefined(name)) {
        return null;
    }
    return _jsx(_Fragment, { children: renderSelectFormValueItems(name, values) });
};
