import type React from "react";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../text";
import type { SelectGroupHeadingProps } from "./types/selectGroupHeading.props";

export const SelectGroupHeading: React.FC<SelectGroupHeadingProps> = (
  props,
) => {
  const { children } = props;

  return (
    <Text as={TEXT_AS.PARAGRAPH} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>
      {children}
    </Text>
  );
};
