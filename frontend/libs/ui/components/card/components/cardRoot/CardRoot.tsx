import type React from "react";
import { cn } from "../../../../helpers/cn";
import { CARD_ROOT_DATA_SLOT, CARD_ROOT_SIZE } from "../../constants/card.root";
import { CARD_ROOT_CLASSES } from "./styles/cardRoot.classes";
import type { CardRootProps } from "./types/cardRoot.props";

export const CardRoot = (props: CardRootProps): React.JSX.Element => {
  const { children, className, size = CARD_ROOT_SIZE.DEFAULT, ...rest } = props;
  const classes = cn(CARD_ROOT_CLASSES, className);

  return <div {...rest} className={classes} data-size={size} data-slot={CARD_ROOT_DATA_SLOT}>{children}</div>;
};
