import type { Meta, StoryObj } from "@storybook/react-vite";
import { DIALOG_SIDE, DIALOG_TYPE, Dialog } from "../index";

const meta = {
  title: "Foundation/Components/Dialog",
  component: Dialog,
  tags: ["autodocs"],
} satisfies Meta<typeof Dialog>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    open: true,
    onOpenChange: () => undefined,
    title: "Review changes",
    description: "Confirm the current selection.",
    children: "Dialog content",
    actions: "Save",
  } };

export const RightDrawer: Story = {
  args: {
    open: true,
    onOpenChange: () => undefined,
    title: "Account details",
    children: "Drawer content",
    side: DIALOG_SIDE.RIGHT,
    type: DIALOG_TYPE.DRAWER,
  },
};
