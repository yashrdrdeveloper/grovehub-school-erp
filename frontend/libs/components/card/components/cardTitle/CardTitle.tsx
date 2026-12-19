import type React from "react";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_TITLE_CLASSES } from "./styles/cardTitle.classes";
import type { CardTitleProps } from "./types/cardTitle.props";

export const CardTitle = (props: CardTitleProps): React.JSX.Element | null => {
  const { children } = props;

  if (_isUndefined(children)) {
    return null;
  }

  return (
    <div className={CARD_TITLE_CLASSES} data-slot={CARD_SLOT.TITLE}>
      {children}
    </div>
  );
};
