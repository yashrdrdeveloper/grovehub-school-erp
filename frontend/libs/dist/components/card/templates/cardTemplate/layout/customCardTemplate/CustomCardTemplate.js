import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../../../utils/cn";
import { CardRoot } from "../../../../components/cardRoot/CardRoot";
import { CARD_TYPE } from "../../../../constants/card.type";
export const CustomCardTemplate = (props) => {
    const { children, className, deviceClassName, type, ...rest } = props;
    const rootClassName = cn(deviceClassName, className);
    const cardType = type ?? CARD_TYPE.CUSTOM;
    return (_jsx(CardRoot, { ...rest, className: rootClassName, "data-card-type": cardType, children: children }));
};
