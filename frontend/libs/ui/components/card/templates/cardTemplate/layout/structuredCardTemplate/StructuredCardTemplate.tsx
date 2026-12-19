import type React from "react";
import { cn } from "../../../../../../helpers/cn";
import { CardContent } from "../../../../components/cardContent/CardContent";
import { CardFooter } from "../../../../components/cardFooter/CardFooter";
import { CardHeader } from "../../../../components/cardHeader/CardHeader";
import { CardRoot } from "../../../../components/cardRoot/CardRoot";
import { CARD_TYPE } from "../../../../constants/card.type";
import type { CardTemplateRendererProps } from "../../types/cardTemplate.rendererProps";

export const StructuredCardTemplate = (props: CardTemplateRendererProps): React.JSX.Element => {
  const {
    action,
    className,
    content,
    deviceClassName,
    description,
    footer,
    header,
    title,
    type,
    ...rest
  } = props;
  const rootClassName = cn(deviceClassName, className);

  return (
    <CardRoot {...rest} className={rootClassName} data-card-type={type ?? CARD_TYPE.STRUCTURED}>
      <CardHeader action={action} description={description} header={header} title={title} />
      <CardContent>{content}</CardContent>
      <CardFooter>{footer}</CardFooter>
    </CardRoot>
  );
};
