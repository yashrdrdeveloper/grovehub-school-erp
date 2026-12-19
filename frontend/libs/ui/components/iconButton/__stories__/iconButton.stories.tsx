import type { Meta, StoryObj } from "@storybook/react-vite";
import { IconButton } from "../IconButton";
import { RotateCw } from "lucide-react";

const meta = {
  title: "Foundation/Components/IconButton",
  component: IconButton,
  tags: ["autodocs"],
} satisfies Meta<typeof IconButton>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    label: "Refresh",
    children: <RotateCw aria-hidden="true" />,
  } };
