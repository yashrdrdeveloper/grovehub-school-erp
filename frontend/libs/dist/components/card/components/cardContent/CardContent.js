import { jsx as _jsx } from "react/jsx-runtime";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_CONTENT_CLASSES } from "./styles/cardContent.classes";
export const CardContent = (props) => {
    const { children } = props;
    return (_jsx("div", { className: CARD_CONTENT_CLASSES, "data-slot": CARD_SLOT.CONTENT, children: children }));
};
