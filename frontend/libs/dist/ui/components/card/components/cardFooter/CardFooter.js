import { jsx as _jsx } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_FOOTER_CLASSES } from "./styles/cardFooter.classes";
export const CardFooter = (props) => {
    const { children } = props;
    if (_isUndefined(children)) {
        return null;
    }
    return (_jsx("div", { className: CARD_FOOTER_CLASSES, "data-slot": CARD_SLOT.FOOTER, children: children }));
};
