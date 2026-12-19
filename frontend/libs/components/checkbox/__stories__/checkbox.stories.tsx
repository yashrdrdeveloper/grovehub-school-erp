import type { Meta, StoryObj } from "@storybook/react-vite";
import { Checkbox } from "../Checkbox";
import { CHECKBOX_VARIANT } from "../constants/checkbox.variant";

const meta = {
  title: "UI/Checkbox",
  component: Checkbox,
  args: { "aria-label": "Accept terms" },
} satisfies Meta<typeof Checkbox>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const Item: Story = {
  args: { children: "Select this option", variant: CHECKBOX_VARIANT.ITEM },
};
