import type { Meta, StoryObj } from "@storybook/react-vite";
import { Tooltip } from "../Tooltip";
import { Button, BUTTON_VARIANT } from "../../button";
import { CONTROL_SIZE } from "../../constants/controlSize";

const meta = {
  title: "Foundation/Components/Tooltip",
  component: Tooltip,
  tags: ["autodocs"],
} satisfies Meta<typeof Tooltip>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    content: "More information",
    children: <Button size={CONTROL_SIZE.SM} variant={BUTTON_VARIANT.OUTLINE}>More</Button>,
  } };
