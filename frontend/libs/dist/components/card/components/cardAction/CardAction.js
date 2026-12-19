import { jsx as _jsx } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_ACTION_CLASSES } from "./styles/cardAction.classes";
export const CardAction = (props) => {
    const { children } = props;
    if (_isUndefined(children)) {
        return null;
    }
    return (_jsx("div", { className: CARD_ACTION_CLASSES, "data-slot": CARD_SLOT.ACTION, children: children }));
};
