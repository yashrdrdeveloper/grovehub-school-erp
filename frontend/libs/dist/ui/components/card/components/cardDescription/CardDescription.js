import { jsx as _jsx } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_DESCRIPTION_CLASSES } from "./styles/cardDescription.classes";
export const CardDescription = (props) => {
    const { children } = props;
    if (_isUndefined(children)) {
        return null;
    }
    return (_jsx("div", { className: CARD_DESCRIPTION_CLASSES, "data-slot": CARD_SLOT.DESCRIPTION, children: children }));
};
