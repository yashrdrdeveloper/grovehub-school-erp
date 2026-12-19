import type { Meta, StoryObj } from "@storybook/react-vite";
import { PasswordInput } from "../PasswordInput";

const meta = {
  title: "Foundation/Components/PasswordInput",
  component: PasswordInput,
  tags: ["autodocs"],
} satisfies Meta<typeof PasswordInput>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    "aria-label": "Password",
    placeholder: "Enter password",
    autoComplete: "current-password",
  } };

export const Disabled: Story = { args: { "aria-label": "Password", placeholder: "Enter password", disabled: true } };
