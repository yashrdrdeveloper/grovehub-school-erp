import type React from "react";
import _isUndefined from "lodash/isUndefined";
import { CardDescription } from "../cardDescription/CardDescription";
import { CardTitle } from "../cardTitle/CardTitle";
import { CARD_HEADER_CONTENT_CLASSES } from "./styles/cardHeaderContent.classes";
import type { CardHeaderContentProps } from "./types/cardHeaderContent.props";

export const CardHeaderContent = (props: CardHeaderContentProps): React.JSX.Element | null => {
  const { description, header, title } = props;
  const hasContent = !_isUndefined(header) || !_isUndefined(title) || !_isUndefined(description);

  if (!hasContent) {
    return null;
  }

  return (
    <div className={CARD_HEADER_CONTENT_CLASSES}>
      {header}
      <CardTitle>{title}</CardTitle>
      <CardDescription>{description}</CardDescription>
    </div>
  );
};
