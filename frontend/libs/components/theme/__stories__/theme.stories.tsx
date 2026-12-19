import type { Meta, StoryObj } from "@storybook/react-vite";
import { Theme } from "../Theme";

const meta = {
  title: "Foundation/Components/Theme",
  component: Theme,
  tags: ["autodocs"],
} satisfies Meta<typeof Theme>;

export default meta;
type Story = StoryObj<typeof meta>;

export const ThemeToggleControl: Story = {
  render: () => (
    <Theme>
      <Theme.Toggle />
    </Theme>
  ),
};
