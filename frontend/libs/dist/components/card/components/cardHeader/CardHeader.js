import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CardAction } from "../cardAction/CardAction";
import { CardHeaderContent } from "../cardHeaderContent/CardHeaderContent";
import { CARD_HEADER_CLASSES } from "./styles/cardHeader.classes";
export const CardHeader = (props) => {
    const { action, description, header, title } = props;
    const hasHeaderContent = !_isUndefined(header) || !_isUndefined(title) || !_isUndefined(description);
    const hasAction = !_isUndefined(action);
    if (!hasHeaderContent && !hasAction) {
        return null;
    }
    return (_jsxs("div", { className: CARD_HEADER_CLASSES, "data-slot": CARD_SLOT.HEADER, children: [_jsx(CardHeaderContent, { description: description, header: header, title: title }), _jsx(CardAction, { children: action })] }));
};
