import { BottomSheetLayout } from "../../../layout/bottomSheetLayout";
import type { GetDropdownTemplateTypeConfig } from "./types/dropdownTemplate.typeConfig";

export const getDropdownTemplateBottomSheetConfig: GetDropdownTemplateTypeConfig = (props) => {
  return { renderer: BottomSheetLayout, rendererProps: props };
};
