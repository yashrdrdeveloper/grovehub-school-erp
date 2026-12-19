import type { Meta, StoryObj } from "@storybook/react-vite";
import { Input } from "../Input";

const meta = {
  title: "Foundation/Components/Input",
  component: Input,
  tags: ["autodocs"],
} satisfies Meta<typeof Input>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: {
    "aria-label": "Email address",
    placeholder: "name@example.com",
    type: "email",
  } };

export const Disabled: Story = { args: { "aria-label": "Email address", placeholder: "name@example.com", disabled: true } };
export const Invalid: Story = { args: { "aria-label": "Email address", placeholder: "name@example.com", invalid: true, "aria-invalid": true } };
