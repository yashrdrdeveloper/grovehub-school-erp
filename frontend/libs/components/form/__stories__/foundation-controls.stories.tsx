import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../../button";
import { Input, INPUT_TYPE } from "../../input";
import { Form } from "../Form";
import { FormField } from "../components/formField";

const meta = {
  title: "Foundation/Compositions/Form controls",
  component: Form,
  parameters: { layout: "centered" },
} satisfies Meta<typeof Form>;

export default meta;
type Story = StoryObj<typeof meta>;

export const CredentialControls: Story = {
  render: () => (
    <Form
      className="w-full max-w-sm"
      onSubmit={(event) => event.preventDefault()}
    >
      <FormField description={__("Use your work email.")} label={__("Email")}>
        <Input autoComplete="email" name="email" type={INPUT_TYPE.EMAIL} />
      </FormField>
      <FormField label={__("Password")}>
        <Input autoComplete="current-password" name="password" type={INPUT_TYPE.SECRET} />
      </FormField>
      <Button fullWidth type="submit">
        {__("Continue")}
      </Button>
    </Form>
  ),
};
