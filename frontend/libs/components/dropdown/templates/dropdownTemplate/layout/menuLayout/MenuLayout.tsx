import _map from "lodash/map";
import type React from "react";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "../../../../components/dropdownMenu";
import { renderAction } from "./helpers/menuLayout.components";
import type { MenuLayoutProps } from "./types/menuLayout.props";

export const MenuLayout = (props: MenuLayoutProps): React.JSX.Element => {
  const {
    actions,
    content,
    contentAlignOffset,
    contentClassName,
    label,
    onOpenChange,
    open,
    trigger,
  } = props;
  return (
    <DropdownMenu onOpenChange={onOpenChange} open={open}>
      <DropdownMenuTrigger asChild>{trigger}</DropdownMenuTrigger>
      <DropdownMenuContent
        align="end"
        alignOffset={contentAlignOffset}
        aria-label={label}
        className={contentClassName}
      >
        {content ?? _map(actions, renderAction)}
      </DropdownMenuContent>
    </DropdownMenu>
  );
};
