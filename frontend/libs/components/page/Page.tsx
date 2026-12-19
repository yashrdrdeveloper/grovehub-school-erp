import type React from "react";
import { cn } from "../../utils/cn";
import { Container } from "../container";
import { PageBody } from "./components/pageBody";
import { PageFooter } from "./components/pageFooter";
import { PageHeader } from "./components/pageHeader";
import type { PageBodyProps } from "./components/types/pageBody.props";
import type { PageFooterProps } from "./components/types/pageFooter.props";
import type { PageHeaderProps } from "./components/types/pageHeader.props";
import type { PageProps } from "./types/page.props";
import { PAGE_CLASSES } from "./styles/page.classes";

const PageRoot: React.FC<PageProps> = (props) => {
  const { children, className, width = "lg", ...rest } = props;

  return (
    <main className={cn(PAGE_CLASSES, className)} {...rest}>
      <Container width={width}>{children}</Container>
    </main>
  );
};

export const Page: React.FC<PageProps> & {
  Header: React.FC<PageHeaderProps>;
  Body: React.FC<PageBodyProps>;
  Footer: React.FC<PageFooterProps>;
} = Object.assign(PageRoot, {
  Header: PageHeader,
  Body: PageBody,
  Footer: PageFooter,
});
