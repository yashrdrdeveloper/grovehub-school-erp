import type { Meta, StoryObj } from "@storybook/react-vite";
import { Button } from "../../button/Button";
import { FormField } from "../../formField/FormField";
import { Input } from "../../input/Input";
import { PasswordInput } from "../../passwordInput/PasswordInput";

const meta = { title: "Foundation/Compositions/Form controls", component: FormField, parameters: { layout: "centered" } } satisfies Meta<typeof FormField>;
export default meta;
type Story = StoryObj<typeof meta>;

export const CredentialControls: Story = { render: () => <form className="w-full max-w-sm space-y-5" onSubmit={(event) => event.preventDefault()}>
  <FormField label="Email" description="Use your work email."><Input autoComplete="email" name="email" placeholder="name@example.com" type="email" /></FormField>
  <FormField label="Password"><PasswordInput autoComplete="current-password" name="password" placeholder="Enter password" /></FormField>
  <Button fullWidth type="submit">Continue</Button>
</form> };
