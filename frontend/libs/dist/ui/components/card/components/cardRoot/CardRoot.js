import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../helpers/cn";
import { CARD_ROOT_DATA_SLOT, CARD_ROOT_SIZE } from "../../constants/card.root";
import { CARD_ROOT_CLASSES } from "./styles/cardRoot.classes";
export const CardRoot = (props) => {
    const { children, className, size = CARD_ROOT_SIZE.DEFAULT, ...rest } = props;
    const classes = cn(CARD_ROOT_CLASSES, className);
    return _jsx("div", { ...rest, className: classes, "data-size": size, "data-slot": CARD_ROOT_DATA_SLOT, children: children });
};
