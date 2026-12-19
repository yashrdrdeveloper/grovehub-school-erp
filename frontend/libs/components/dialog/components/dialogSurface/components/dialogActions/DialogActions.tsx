import type React from "react";
import _isNil from "lodash/isNil";
import { DIALOG_FOOTER_CLASSES } from "../../styles/dialogSurface.classes";
import type { DialogActionsProps } from "./types/dialogActions.props";

export const DialogActions = (props: DialogActionsProps): React.JSX.Element | null => {
  const { actions } = props;

  if (_isNil(actions) || actions === false) {
    return null;
  }

  return <div className={DIALOG_FOOTER_CLASSES}>{actions}</div>;
};
