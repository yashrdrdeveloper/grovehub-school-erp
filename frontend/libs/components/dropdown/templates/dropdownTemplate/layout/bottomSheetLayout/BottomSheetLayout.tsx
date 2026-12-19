import map from "lodash/map";
import type React from "react";
import { CONTAINER_TYPE, Container } from "../../../../../container";
import { DIALOG_SIDE, DIALOG_TYPE, Dialog } from "../../../../../dialog";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_BOTTOM_SHEET_CONTENT_CLASSES } from "../../../../styles/dropdown.bottomSheet";
import { DropdownSheetAction } from "./components/dropdownSheetAction";
import type { DropdownAction } from "../../../../types/dropdown.props";
import type { BottomSheetLayoutProps } from "./types/bottomSheetLayout.props";

export const BottomSheetLayout = (props: BottomSheetLayoutProps): React.JSX.Element => {
  const { actions, content, contentClassName, label, onOpenChange, open, trigger } = props;
  const renderAction = (action: DropdownAction): React.JSX.Element => <DropdownSheetAction action={action} key={action.id} onClose={() => onOpenChange(false)} />;

  return (
    <Dialog contentClassName={cn(DROPDOWN_BOTTOM_SHEET_CONTENT_CLASSES, contentClassName)} onOpenChange={onOpenChange} open={open} side={DIALOG_SIDE.BOTTOM} title={label} trigger={trigger} type={DIALOG_TYPE.DRAWER}>
      {content ?? <Container gap="xs" type={CONTAINER_TYPE.STACK}>{map(actions, renderAction)}</Container>}
    </Dialog>
  );
};
