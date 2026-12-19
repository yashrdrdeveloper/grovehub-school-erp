import type React from "react";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_DESCRIPTION_CLASSES } from "./styles/cardDescription.classes";
import type { CardDescriptionProps } from "./types/cardDescription.props";

export const CardDescription = (props: CardDescriptionProps): React.JSX.Element | null => {
  const { children } = props;

  if (_isUndefined(children)) {
    return null;
  }

  return (
    <div className={CARD_DESCRIPTION_CLASSES} data-slot={CARD_SLOT.DESCRIPTION}>
      {children}
    </div>
  );
};
