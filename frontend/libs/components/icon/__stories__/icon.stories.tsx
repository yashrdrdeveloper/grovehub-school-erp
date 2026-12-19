import type { Meta, StoryObj } from "@storybook/react-vite";
import { UserRound } from "lucide-react";
import { Icon } from "../Icon";
import { ICON_SIZE, ICON_TYPE } from "../index";

const meta = {
  title: "Foundation/Components/Icon",
  component: Icon,
  tags: ["autodocs"],
} satisfies Meta<typeof Icon>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    icon: UserRound,
    label: "Account",
  },
};

export const Filled: Story = {
  args: {
    icon: UserRound,
    iconType: ICON_TYPE.FILLED,
    label: "Account",
    size: ICON_SIZE.LARGE,
  },
};
