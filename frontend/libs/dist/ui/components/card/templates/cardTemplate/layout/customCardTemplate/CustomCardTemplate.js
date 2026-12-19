import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../../../helpers/cn";
import { CardRoot } from "../../../../components/cardRoot/CardRoot";
import { CARD_DENSITY } from "../../../../constants/card.density";
import { CARD_TYPE } from "../../../../constants/card.type";
import { CARD_DENSITY_CLASSES } from "../../../../styles/card.classes";
import { isCustomCard } from "../../helpers/cardTemplate.general";
export const CustomCardTemplate = (props) => {
    if (!isCustomCard(props)) {
        return null;
    }
    const { children, className, density = CARD_DENSITY.COMFORTABLE, type, ...rest } = props;
    const rootClassName = cn(CARD_DENSITY_CLASSES[density], className);
    const cardType = type ?? CARD_TYPE.CUSTOM;
    return (_jsx(CardRoot, { ...rest, className: rootClassName, "data-card-type": cardType, children: children }));
};
