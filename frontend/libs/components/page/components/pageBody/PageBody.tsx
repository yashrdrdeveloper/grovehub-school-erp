import type React from "react";
import { cn } from "../../../../utils/cn";
import { Container } from "../../../container";
import { CONTAINER_TYPE } from "../../../container/constants/container.type";
import type { PageBodyProps } from "../types/pageBody.props";
import { PAGE_BODY_CLASSES } from "./styles/pageBody.classes";

export const PageBody: React.FC<PageBodyProps> = (props) => {
  const { children, className, ...rest } = props;

  return (
    <Container className={cn(PAGE_BODY_CLASSES, className)} type={CONTAINER_TYPE.SECTION} {...rest}>
      {children}
    </Container>
  );
};
