import _gt from "lodash/gt";
import _size from "lodash/size";
import { X } from "lucide-react";
import { Button, BUTTON_VARIANT } from "../../../../button";
import { CONTROL_SIZE } from "../../../../constants/controlSize";
import { SELECT_SEARCH_CLEAR_LABEL } from "../../../constants/select.text";
import { SELECT_INPUT_CLEAR_BUTTON_CLASSES } from "../styles/selectInput.classes";
import type { GetSelectInputClearAction } from "./types/selectInput.components";

export const getSelectInputClearAction: GetSelectInputClearAction = (input) => {
  const { clearSearch, value } = input;
  const hasSearchValue = _gt(_size(value), 0);

  if (!hasSearchValue) {
    return null;
  }

  return (
    <Button
      aria-label={__(SELECT_SEARCH_CLEAR_LABEL)}
      className={SELECT_INPUT_CLEAR_BUTTON_CLASSES}
      onClick={clearSearch}
      size={CONTROL_SIZE.SM}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      <X aria-hidden="true" />
    </Button>
  );
};
