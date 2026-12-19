import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { cn } from "../../../../../../helpers/cn";
import { CardContent } from "../../../../components/cardContent/CardContent";
import { CardFooter } from "../../../../components/cardFooter/CardFooter";
import { CardHeader } from "../../../../components/cardHeader/CardHeader";
import { CardRoot } from "../../../../components/cardRoot/CardRoot";
import { CARD_DENSITY } from "../../../../constants/card.density";
import { CARD_TYPE } from "../../../../constants/card.type";
import { CARD_DENSITY_CLASSES } from "../../../../styles/card.classes";
import { isCustomCard } from "../../helpers/cardTemplate.general";
export const StructuredCardTemplate = (props) => {
    if (isCustomCard(props)) {
        return null;
    }
    const { action, className, content, density = CARD_DENSITY.COMFORTABLE, description, footer, header, title, type, ...rest } = props;
    const rootClassName = cn(CARD_DENSITY_CLASSES[density], className);
    return (_jsxs(CardRoot, { ...rest, className: rootClassName, "data-card-type": type ?? CARD_TYPE.STRUCTURED, children: [_jsx(CardHeader, { action: action, description: description, header: header, title: title }), _jsx(CardContent, { children: content }), _jsx(CardFooter, { children: footer })] }));
};
