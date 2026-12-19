import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button, BUTTON_VARIANT } from "../index";
import { CONTROL_SIZE } from "../../types/controlSize";

const meta = {
  title: "Foundation/Components/Button",
  component: Button,
  tags: ["autodocs"],
} satisfies Meta<typeof Button>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    children: "Continue",
  },
};

export const Pending: Story = {
  args: { children: "Saving", loading: true },
};

export const Destructive: Story = {
  args: { children: "Remove access", variant: BUTTON_VARIANT.DESTRUCTIVE },
};

export const ResponsiveSizes: Story = {
  args: { children: "Size examples" },
  render: () => (
    <div className="flex flex-wrap items-center gap-3">
      <Button size={CONTROL_SIZE.SM}>Small</Button>
      <Button size={CONTROL_SIZE.MD}>Medium</Button>
      <Button size={CONTROL_SIZE.LG}>Large</Button>
      <Button size={CONTROL_SIZE.XL}>Extra large</Button>
    </div>
  ),
};
