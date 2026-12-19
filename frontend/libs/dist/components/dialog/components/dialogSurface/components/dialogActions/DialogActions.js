import { jsx as _jsx } from "react/jsx-runtime";
import _isNil from "lodash/isNil";
import { DIALOG_FOOTER_CLASSES } from "../../styles/dialogSurface.classes";
export const DialogActions = (props) => {
    const { actions } = props;
    if (_isNil(actions) || actions === false) {
        return null;
    }
    return _jsx("div", { className: DIALOG_FOOTER_CLASSES, children: actions });
};
