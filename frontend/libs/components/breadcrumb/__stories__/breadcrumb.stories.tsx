import type { Meta, StoryObj } from "@storybook/react-vite";
import { Breadcrumb } from "../Breadcrumb";

const meta = {
  title: "Foundation/Components/Breadcrumb",
  component: Breadcrumb,
  tags: ["autodocs"],
} satisfies Meta<typeof Breadcrumb>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    label: "Breadcrumb",
    items: [
      { label: "Settings", href: "#settings" },
      { label: "Profile", current: true },
    ],
  },
};

export const LongPath: Story = {
  args: {
    label: "Breadcrumb",
    items: [
      { label: "Workspace", href: "#workspace" },
      { label: "People", href: "#people" },
      { label: "Staff", href: "#staff" },
      { label: "Profile", current: true },
    ],
  },
};
