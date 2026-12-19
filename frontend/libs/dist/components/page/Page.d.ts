import type React from "react";
import type { PageBodyProps } from "./components/types/pageBody.props";
import type { PageFooterProps } from "./components/types/pageFooter.props";
import type { PageHeaderProps } from "./components/types/pageHeader.props";
import type { PageProps } from "./types/page.props";
export declare const Page: React.FC<PageProps> & {
    Header: React.FC<PageHeaderProps>;
    Body: React.FC<PageBodyProps>;
    Footer: React.FC<PageFooterProps>;
};
