import { jsx as _jsx } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_TITLE_CLASSES } from "./styles/cardTitle.classes";
export const CardTitle = (props) => {
    const { children } = props;
    if (_isUndefined(children)) {
        return null;
    }
    return (_jsx("div", { className: CARD_TITLE_CLASSES, "data-slot": CARD_SLOT.TITLE, children: children }));
};
