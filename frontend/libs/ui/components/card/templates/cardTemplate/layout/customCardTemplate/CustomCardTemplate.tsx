import type React from "react";
import { cn } from "../../../../../../helpers/cn";
import { CardRoot } from "../../../../components/cardRoot/CardRoot";
import { CARD_TYPE } from "../../../../constants/card.type";
import type { CardTemplateRendererProps } from "../../types/cardTemplate.rendererProps";

export const CustomCardTemplate = (props: CardTemplateRendererProps): React.JSX.Element => {
  const { children, className, deviceClassName, type, ...rest } = props;
  const rootClassName = cn(deviceClassName, className);
  const cardType = type ?? CARD_TYPE.CUSTOM;

  return (
    <CardRoot {...rest} className={rootClassName} data-card-type={cardType}>
      {children}
    </CardRoot>
  );
};
