import type React from "react";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_FOOTER_CLASSES } from "./styles/cardFooter.classes";
import type { CardFooterProps } from "./types/cardFooter.props";

export const CardFooter = (props: CardFooterProps): React.JSX.Element | null => {
  const { children } = props;

  if (_isUndefined(children)) {
    return null;
  }

  return (
    <div className={CARD_FOOTER_CLASSES} data-slot={CARD_SLOT.FOOTER}>
      {children}
    </div>
  );
};
