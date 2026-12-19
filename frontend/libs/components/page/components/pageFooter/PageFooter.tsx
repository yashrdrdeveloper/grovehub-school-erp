import type React from "react";
import { cn } from "../../../../utils/cn";
import { Container } from "../../../container";
import { CONTAINER_TYPE } from "../../../container/constants/container.type";
import type { PageFooterProps } from "../types/pageFooter.props";
import { PAGE_FOOTER_CLASSES } from "./styles/pageFooter.classes";

export const PageFooter: React.FC<PageFooterProps> = (props) => {
  const { children, className, ...rest } = props;

  return (
    <Container className={cn(PAGE_FOOTER_CLASSES, className)} type={CONTAINER_TYPE.SECTION} {...rest}>
      {children}
    </Container>
  );
};
