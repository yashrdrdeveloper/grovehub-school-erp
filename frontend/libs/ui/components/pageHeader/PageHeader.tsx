import type React from "react";
import { CONTAINER_TYPE, Container } from "../container";
import { TEXT_AS, TEXT_TONE, Text } from "../text";
import type { PageHeaderProps } from "./types/pageHeader.props";
import { PAGE_HEADER_CLASSES, PAGE_HEADER_CONTENT_CLASSES } from "./styles/pageHeader.classes";

export const PageHeader = (props: PageHeaderProps): React.JSX.Element => {
  const { actions, description, title } = props;
  let descriptionNode: React.ReactNode;
  if (description !== undefined) descriptionNode = <Text tone={TEXT_TONE.MUTE}>{description}</Text>;
  return <Container align="center" className={PAGE_HEADER_CLASSES} gap="md" type={CONTAINER_TYPE.FLEX} wrap><Container className={PAGE_HEADER_CONTENT_CLASSES} gap="xs" type={CONTAINER_TYPE.STACK}><Text as={TEXT_AS.H1}>{title}</Text>{descriptionNode}</Container>{actions}</Container>;
};
