import type { Meta, StoryObj } from "@storybook/react-vite";
import { Link } from "../Link";

const meta = {
  title: "Foundation/Components/Link",
  component: Link,
  tags: ["autodocs"],
} satisfies Meta<typeof Link>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    href: "#details",
    children: "View details",
  } };
