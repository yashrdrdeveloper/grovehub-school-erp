import type { Meta, StoryObj } from "@storybook/react-vite";
import { SEPARATOR_ORIENTATION, Separator } from "../index";

const meta = {
  title: "Foundation/Components/Separator",
  component: Separator,
  tags: ["autodocs"],
} satisfies Meta<typeof Separator>;

export default meta;

type Story = StoryObj<typeof meta>;

export const Horizontal: Story = {
  args: {
    decorative: true,
    orientation: SEPARATOR_ORIENTATION.HORIZONTAL,
  },
  render: (args) => (
    <div className="w-64 space-y-3">
      <span>First item</span>
      <Separator {...args} />
      <span>Second item</span>
    </div>
  ),
};

export const Vertical: Story = {
  args: {
    decorative: true,
    orientation: SEPARATOR_ORIENTATION.VERTICAL,
  },
  render: (args) => (
    <div className="flex h-8 items-center gap-3">
      <span>First item</span>
      <Separator {...args} />
      <span>Second item</span>
    </div>
  ),
};
