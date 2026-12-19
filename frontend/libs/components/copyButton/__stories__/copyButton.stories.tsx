import type { Meta, StoryObj } from "@storybook/react-vite";
import { CopyButton } from "../index";

const meta = {
  title: "Foundation/Components/Copy Button",
  component: CopyButton,
  args: { value: "admin@riverdalehs.edu" },
  tags: ["autodocs"],
} satisfies Meta<typeof CopyButton>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const Disabled: Story = {
  args: { disabled: true },
};
