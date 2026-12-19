import type React from "react";
import { Container } from "../container/Container";
import type { PageLayoutProps } from "./types/pageLayout.props";
import { cn } from "../../helpers/cn";
import { PAGE_LAYOUT_CLASSES } from "./styles/pageLayout.classes";

export const PageLayout = (props: PageLayoutProps): React.JSX.Element => {
  const { children, className, width = "lg", ...rest } = props;
  return <main className={cn(PAGE_LAYOUT_CLASSES, className)} {...rest}><Container width={width}>{children}</Container></main>;
};
