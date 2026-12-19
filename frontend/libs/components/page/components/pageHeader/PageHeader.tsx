import type React from "react";
import { cn } from "../../../../utils/cn";
import { Container } from "../../../container";
import { CONTAINER_TYPE } from "../../../container/constants/container.type";
import { Text, TEXT_AS, TEXT_TONE } from "../../../text";
import type { PageHeaderProps } from "../types/pageHeader.props";
import { PAGE_HEADER_CLASSES, PAGE_HEADER_CONTENT_CLASSES } from "./styles/pageHeader.classes";

export const PageHeader: React.FC<PageHeaderProps> = (props) => {
  const { actions, children, className, description, title, ...rest } = props;
  const hasHeading = title !== undefined || description !== undefined;

  return (
    <Container
      align="center"
      className={cn(PAGE_HEADER_CLASSES, className)}
      gap="md"
      type={CONTAINER_TYPE.FLEX}
      wrap
      {...rest}
    >
      {children}
      {hasHeading && (
        <Container className={PAGE_HEADER_CONTENT_CLASSES} gap="xs" type={CONTAINER_TYPE.STACK}>
          {title !== undefined && <Text as={TEXT_AS.H1}>{title}</Text>}
          {description !== undefined && <Text tone={TEXT_TONE.MUTE}>{description}</Text>}
        </Container>
      )}
      {actions}
    </Container>
  );
};
