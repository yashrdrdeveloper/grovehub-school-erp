import map from "lodash/map";
import { useMediaQuery } from "../../../hooks/useMediaQuery/useMediaQuery";
import { useState } from "react";
import type React from "react";
import { DROPDOWN_ACTION_BUTTON_CLASSES } from "./styles/dropdown.itemClasses";
import { DROPDOWN_TOUCH_QUERY } from "./constants/dropdown.touchQuery";
import { Button } from "../button/Button";
import { DIALOG_SIDE, DIALOG_TYPE, Dialog } from "../dialog";
import { CONTAINER_TYPE, Container } from "../container";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "./components/dropdownMenu/DropdownMenu";
import { getDropdownActionClassName } from "./helpers/getDropdownActionClassName";
import { getDropdownActionVariant } from "./helpers/getDropdownActionVariant";
import type { DropdownAction, DropdownProps } from "./types/dropdown.props";

const DropdownActionButton: React.FC<{ action: DropdownAction; onClose: () => void }> = (props) => {
  const { action, onClose } = props;
  const handleSelect = (): void => {
    action.onSelect();
    onClose();
  };
  const variant = getDropdownActionVariant(action);
  return <Button className={DROPDOWN_ACTION_BUTTON_CLASSES} disabled={action.disabled} fullWidth onClick={handleSelect} variant={variant}>{action.label}</Button>;
};

export const Dropdown: React.FC<DropdownProps> = (props) => {
  const { actions, label, trigger } = props;
  const isTouchSurface = useMediaQuery(DROPDOWN_TOUCH_QUERY);
  const [open, setOpen] = useState(false);
  const renderAction = (action: DropdownAction): React.JSX.Element => <DropdownActionButton action={action} key={action.id} onClose={() => setOpen(false)} />;
  const renderMenuItem = (action: DropdownAction): React.JSX.Element => <DropdownMenuItem className={getDropdownActionClassName(action)} disabled={action.disabled} key={action.id} onSelect={action.onSelect}>{action.label}</DropdownMenuItem>;
  if (isTouchSurface) return <Dialog description={label} onOpenChange={setOpen} open={open} side={DIALOG_SIDE.BOTTOM} title={label} trigger={trigger} type={DIALOG_TYPE.DRAWER}><Container gap="xs" type={CONTAINER_TYPE.STACK}>{map(actions, renderAction)}</Container></Dialog>;
  return <DropdownMenu><DropdownMenuTrigger asChild>{trigger}</DropdownMenuTrigger><DropdownMenuContent align="end" aria-label={label}>{map(actions, renderMenuItem)}</DropdownMenuContent></DropdownMenu>;
};
