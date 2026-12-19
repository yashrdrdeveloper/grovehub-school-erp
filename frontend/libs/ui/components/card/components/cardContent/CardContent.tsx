import type React from "react";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_CONTENT_CLASSES } from "./styles/cardContent.classes";
import type { CardContentProps } from "./types/cardContent.props";

export const CardContent = (props: CardContentProps): React.JSX.Element => {
  const { children } = props;

  return (
    <div className={CARD_CONTENT_CLASSES} data-slot={CARD_SLOT.CONTENT}>
      {children}
    </div>
  );
};
