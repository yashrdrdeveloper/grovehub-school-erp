import type { Meta, StoryObj } from "@storybook/react-vite";
import { PageHeader } from "../PageHeader";

const meta = {
  title: "Foundation/Components/PageHeader",
  component: PageHeader,
  tags: ["autodocs"],
} satisfies Meta<typeof PageHeader>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    title: "Account details",
    description: "Review the information below.",
  } };
