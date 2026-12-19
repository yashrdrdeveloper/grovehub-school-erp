import type React from "react";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CARD_ACTION_CLASSES } from "./styles/cardAction.classes";
import type { CardActionProps } from "./types/cardAction.props";

export const CardAction = (props: CardActionProps): React.JSX.Element | null => {
  const { children } = props;

  if (_isUndefined(children)) {
    return null;
  }

  return (
    <div className={CARD_ACTION_CLASSES} data-slot={CARD_SLOT.ACTION}>
      {children}
    </div>
  );
};
