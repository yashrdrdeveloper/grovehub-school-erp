import type { Meta, StoryObj } from "@storybook/react-vite";
import type React from "react";
import { useState } from "react";
import { Input, INPUT_TYPE } from "../index";
import type { DateRangeValue, PhoneCountryOption, PhoneNumberValue } from "../index";

const meta = {
  title: "Foundation/Components/Input",
  component: Input,
  tags: ["autodocs"],
} satisfies Meta<typeof Input>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    "aria-label": "Name",
    placeholder: "Enter your name",
  },
};

export const Email: Story = {
  args: {
    "aria-label": "Email address",
    autoComplete: "email",
    placeholder: "name@example.com",
    type: INPUT_TYPE.EMAIL,
  },
};

export const Number: Story = {
  args: {
    "aria-label": "Student count",
    defaultValue: 12345.67,
    type: INPUT_TYPE.NUMBER,
  },
};

export const Currency: Story = {
  args: {
    "aria-label": "Tuition amount",
    currency: "USD",
    defaultValue: 1250,
    type: INPUT_TYPE.CURRENCY,
  },
};

export const Secret: Story = {
  args: {
    "aria-label": "Password",
    autoComplete: "current-password",
    placeholder: "Enter password",
    type: INPUT_TYPE.SECRET,
  },
};

export const CopyableAndClearable: Story = {
  render: () => <CopyableAndClearableInput />,
};

export const PhoneNumber: Story = {
  render: () => <ResponsivePhoneNumberInput />,
};

export const Date: Story = {
  render: () => <SingleDateInput />,
};

export const DateRange: Story = {
  render: () => <DateRangeInput />,
};

export const Time: Story = {
  args: {
    "aria-label": "Start time",
    type: INPUT_TYPE.TIME,
  },
};

export const DateTime: Story = {
  args: {
    "aria-label": "Appointment date and time",
    type: INPUT_TYPE.DATE_TIME,
  },
};

export const Disabled: Story = {
  args: {
    "aria-label": "Email address",
    placeholder: "name@example.com",
    disabled: true,
  },
};
export const Invalid: Story = {
  args: {
    "aria-label": "Email address",
    placeholder: "name@example.com",
    invalid: true,
    "aria-invalid": true,
  },
};

const PHONE_COUNTRY_OPTIONS: readonly PhoneCountryOption[] = [
  { countryCode: "+1", label: "United States (+1)" },
  { countryCode: "+44", label: "United Kingdom (+44)" },
  { countryCode: "+91", label: "India (+91)" },
];

const CopyableAndClearableInput = (): React.JSX.Element => {
  const [value, setValue] = useState("School administrator");
  const onClear = (): void => setValue("");
  const onChange: React.ChangeEventHandler<HTMLInputElement> = (event) => {
    setValue(event.currentTarget.value);
  };

  return (
    <Input
      aria-label="Display name"
      clearable
      copyEnabled
      onChange={onChange}
      onClear={onClear}
      value={value}
    />
  );
};

const ResponsivePhoneNumberInput = (): React.JSX.Element => {
  const [value, setValue] = useState<PhoneNumberValue>({
    countryCode: "+91",
    value: "9876543210",
  });

  return (
    <Input
      aria-label="Phone number"
      countryOptions={PHONE_COUNTRY_OPTIONS}
      onValueChange={setValue}
      type={INPUT_TYPE.PHONE_NUMBER}
      value={value}
    />
  );
};

const SingleDateInput = (): React.JSX.Element => {
  const [value, setValue] = useState(Date.UTC(2026, 11, 24));

  return <Input aria-label="Start date" onValueChange={setValue} type={INPUT_TYPE.DATE} value={value} />;
};

const DateRangeInput = (): React.JSX.Element => {
  const [value, setValue] = useState<DateRangeValue>({ startDate: Date.UTC(2026, 11, 1), endDate: Date.UTC(2026, 11, 15), presetId: "CUSTOM" });

  return <Input aria-label="Date range" clearable onValueChange={setValue} type={INPUT_TYPE.DATE_RANGE} value={value} />;
};
