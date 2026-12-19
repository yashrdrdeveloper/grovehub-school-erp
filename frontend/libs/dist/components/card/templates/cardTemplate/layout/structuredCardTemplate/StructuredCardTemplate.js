import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { cn } from "../../../../../../utils/cn";
import { CardContent } from "../../../../components/cardContent/CardContent";
import { CardFooter } from "../../../../components/cardFooter/CardFooter";
import { CardHeader } from "../../../../components/cardHeader/CardHeader";
import { CardRoot } from "../../../../components/cardRoot/CardRoot";
import { CARD_TYPE } from "../../../../constants/card.type";
export const StructuredCardTemplate = (props) => {
    const { action, className, content, deviceClassName, description, footer, header, title, type, ...rest } = props;
    const rootClassName = cn(deviceClassName, className);
    return (_jsxs(CardRoot, { ...rest, className: rootClassName, "data-card-type": type ?? CARD_TYPE.STRUCTURED, children: [_jsx(CardHeader, { action: action, description: description, header: header, title: title }), _jsx(CardContent, { children: content }), _jsx(CardFooter, { children: footer })] }));
};
