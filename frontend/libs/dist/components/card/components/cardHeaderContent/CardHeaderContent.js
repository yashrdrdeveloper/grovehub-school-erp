import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import { CardDescription } from "../cardDescription/CardDescription";
import { CardTitle } from "../cardTitle/CardTitle";
import { CARD_HEADER_CONTENT_CLASSES } from "./styles/cardHeaderContent.classes";
export const CardHeaderContent = (props) => {
    const { description, header, title } = props;
    const hasContent = !_isUndefined(header) || !_isUndefined(title) || !_isUndefined(description);
    if (!hasContent) {
        return null;
    }
    return (_jsxs("div", { className: CARD_HEADER_CONTENT_CLASSES, children: [header, _jsx(CardTitle, { children: title }), _jsx(CardDescription, { children: description })] }));
};
