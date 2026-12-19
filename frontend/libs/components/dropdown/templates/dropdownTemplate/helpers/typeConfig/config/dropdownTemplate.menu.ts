import { MenuLayout } from "../../../layout/menuLayout";
import type { GetDropdownTemplateTypeConfig } from "./types/dropdownTemplate.typeConfig";

export const getDropdownTemplateMenuConfig: GetDropdownTemplateTypeConfig = (props) => {
  return { renderer: MenuLayout, rendererProps: props };
};
