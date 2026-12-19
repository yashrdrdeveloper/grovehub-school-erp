import type React from "react";
import _isUndefined from "lodash/isUndefined";
import { CARD_SLOT } from "../../constants/card.slot";
import { CardAction } from "../cardAction/CardAction";
import { CardHeaderContent } from "../cardHeaderContent/CardHeaderContent";
import { CARD_HEADER_CLASSES } from "./styles/cardHeader.classes";
import type { CardHeaderProps } from "./types/cardHeader.props";

export const CardHeader = (props: CardHeaderProps): React.JSX.Element | null => {
  const { action, description, header, title } = props;
  const hasHeaderContent = !_isUndefined(header) || !_isUndefined(title) || !_isUndefined(description);
  const hasAction = !_isUndefined(action);

  if (!hasHeaderContent && !hasAction) {
    return null;
  }

  return (
    <div className={CARD_HEADER_CLASSES} data-slot={CARD_SLOT.HEADER}>
      <CardHeaderContent description={description} header={header} title={title} />
      <CardAction>{action}</CardAction>
    </div>
  );
};
