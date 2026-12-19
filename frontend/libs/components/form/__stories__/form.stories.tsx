import type { Meta, StoryObj } from "@storybook/react-vite";
import { Input, INPUT_TYPE } from "../../input";
import { Form } from "../Form";
import { FormField } from "../components/formField";

const meta = {
  title: "Foundation/Components/Form",
  component: Form,
  tags: ["autodocs"],
} satisfies Meta<typeof Form>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: () => (
    <Form className="w-full max-w-sm">
      <FormField label={__("Email address")}>
        <Input autoComplete="email" name="email" type={INPUT_TYPE.EMAIL} />
      </FormField>
    </Form>
  ),
};
