import type React from "react";
import { Container, CONTAINER_TYPE } from "../../../container";
import { SELECT_ACCESSIBILITY_ROLE } from "../../constants/select.accessibility";
import { SELECT_OPTION_GROUP_CLASSES } from "./styles/selectOptionGroup.classes";
import {
  getSelectOptionGroupHeading,
  getSelectOptionGroupItems,
} from "./helpers/selectOptionGroup.components";
import type { SelectOptionGroupProps } from "./types/selectOptionGroup.props";

export const SelectOptionGroup = <TData, TValue>(
  props: SelectOptionGroupProps<TData, TValue>,
): React.JSX.Element => {
  const { group } = props;
  const { label } = group;
  const heading = getSelectOptionGroupHeading(label);
  const items = getSelectOptionGroupItems(props);

  return (
    <Container
      aria-label={label}
      className={SELECT_OPTION_GROUP_CLASSES}
      gap="xs"
      role={SELECT_ACCESSIBILITY_ROLE.GROUP}
      type={CONTAINER_TYPE.STACK}
    >
      {heading}
      {items}
    </Container>
  );
};
