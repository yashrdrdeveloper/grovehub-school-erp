import * as React from "react";
import { TEXT_AS } from "./constants/text.as";
import { TEXT_SIZE } from "./constants/text.size";
import { TEXT_TONE } from "./constants/text.tone";
import { cn } from "../../helpers/cn";
import { TEXT_TONE_CLASSES } from "./styles/text.classes";
import { TextTemplate } from "./templates/textTemplate/TextTemplate";
import type { TextProps } from "./types/text.props";

export const Text = (props: TextProps): React.JSX.Element => {
  const { as = TEXT_AS.PARAGRAPH, children, className, size = TEXT_SIZE.MEDIUM, tone = TEXT_TONE.PRIMARY, ...rest } = props;

  return (
    <TextTemplate {...rest} as={as} className={cn(TEXT_TONE_CLASSES[tone], className)} size={size}>
      {children}
    </TextTemplate>
  );
};
