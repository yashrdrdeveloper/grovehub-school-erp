import type { Meta, StoryObj } from "@storybook/react-vite";
import { PageLayout } from "../PageLayout";

const meta = {
  title: "Foundation/Components/PageLayout",
  component: PageLayout,
  tags: ["autodocs"],
} satisfies Meta<typeof PageLayout>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    children: "Page content",
    width: "lg",
  } };
