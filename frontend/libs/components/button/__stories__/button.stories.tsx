import type { Meta, StoryObj } from "@storybook/react-vite";
import { ChevronRight, Plus, RotateCw } from "lucide-react";
import { Button, BUTTON_VARIANT } from "../index";
import { CONTROL_SIZE } from "../../constants/controlSize";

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

export const PendingWithPrefix: Story = {
  args: {
    children: "Saving",
    loading: true,
    prefix: <Plus aria-hidden="true" />,
  },
};

export const Destructive: Story = {
  args: { children: "Remove access", variant: BUTTON_VARIANT.DESTRUCTIVE },
};

export const IconOnly: Story = {
  args: {
    "aria-label": "Refresh",
    children: <RotateCw aria-hidden="true" />,
    iconOnly: true,
    type: "button",
  },
};

export const IconOnMobileAndTablet: Story = {
  args: {
    children: "Add user",
    prefix: <Plus aria-hidden="true" />,
    showIconOnMobileAndTablet: true,
  },
};

export const PrefixAndSuffix: Story = {
  args: {
    children: "Continue",
    prefix: <Plus aria-hidden="true" />,
    suffix: <ChevronRight aria-hidden="true" />,
  },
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
