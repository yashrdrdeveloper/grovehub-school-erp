import type React from "react";
import { useState } from "react";
import { House, Users, Settings } from "lucide-react";
import _isArray from "lodash/isArray";
import { Alert } from "@groovehub/frontend-libs/components/alert";
import {
  Avatar,
  AVATAR_SIZE,
} from "@groovehub/frontend-libs/components/avatar";
import {
  Button,
  BUTTON_VARIANT,
} from "@groovehub/frontend-libs/components/button";
import { Card, CARD_TYPE } from "@groovehub/frontend-libs/components/card";
import { Dialog } from "@groovehub/frontend-libs/components/dialog";
import { Dropdown } from "@groovehub/frontend-libs/components/dropdown";
import { FormField } from "@groovehub/frontend-libs/components/form";
import { Form } from "@groovehub/frontend-libs/components/form";
import { Breadcrumb } from "@groovehub/frontend-libs/components/breadcrumb";
import { Checkbox } from "@groovehub/frontend-libs/components/checkbox";
import { Code } from "@groovehub/frontend-libs/components/code";
import { CopyButton } from "@groovehub/frontend-libs/components/copyButton";
import { CountryPicker } from "@groovehub/frontend-libs/components/countryPicker";
import { Icon } from "@groovehub/frontend-libs/components/icon";
import { Link } from "@groovehub/frontend-libs/components/link";
import { Page } from "@groovehub/frontend-libs/components/page";
import { Separator } from "@groovehub/frontend-libs/components/separator";
import { Sidebar } from "@groovehub/frontend-libs/components/sidebar";
import { Skeleton } from "@groovehub/frontend-libs/components/skeleton";
import { Spinner } from "@groovehub/frontend-libs/components/spinner";
import { Theme } from "@groovehub/frontend-libs/components/theme";
import { Tooltip } from "@groovehub/frontend-libs/components/tooltip";
import { LibraryProvider } from "@groovehub/frontend-libs/providers/libraryProvider";
import { LocalizationProvider } from "@groovehub/frontend-libs/providers/localizationProvider";
import {
  Input,
  INPUT_DATE_RANGE_PRESET,
  INPUT_TYPE,
} from "@groovehub/frontend-libs/components/input";
import {
  Select,
  SELECT_RENDER_TYPE,
  SELECT_TYPE,
} from "@groovehub/frontend-libs/components/select";
import type { SelectFieldOptionMapper } from "@groovehub/frontend-libs/components/select";
import {
  Text,
  TEXT_AS,
  TEXT_SIZE,
  TEXT_TONE,
} from "@groovehub/frontend-libs/components/text";
import { useBreakpoint } from "@groovehub/frontend-libs/hooks/useBreakpoint";
import {
  CONTAINER_TYPE,
  Container,
} from "@groovehub/frontend-libs/components/container";
import {
  PLAYGROUND_OPTIONS,
  PLAYGROUND_PHONE_COUNTRIES,
} from "../../../constants/library.entries";
import { loadPlaygroundUsers } from "./libraryPreview.asyncSearch";
import type { PlaygroundUser } from "../../../types/libraryPreview.user";

const noop = (): void => undefined;

const ButtonPlayground = (): React.JSX.Element => {
  const [created, setCreated] = useState(false);
  const label = getButtonPlaygroundLabel(created);
  const status = getButtonPlaygroundStatus(created);
  const handleClick = (): void => setCreated(true);

  return (
    <Container className="w-full max-w-sm" gap="sm" type={CONTAINER_TYPE.STACK}>
      <Button onClick={handleClick} variant={BUTTON_VARIANT.PRIMARY}>
        {label}
      </Button>
      <Text aria-live="polite" size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>
        {status}
      </Text>
    </Container>
  );
};

const getButtonPlaygroundLabel = (created: boolean): string => {
  if (created) return "Created";
  return "Create user";
};

const getButtonPlaygroundStatus = (created: boolean): string => {
  if (created) return "The action completed.";
  return "Press the button to run the example action.";
};

const DropdownPlayground = (): React.JSX.Element => {
  const [selectedAction, setSelectedAction] = useState("");
  const actions = getDropdownPlaygroundActions(setSelectedAction);
  const status = getDropdownPlaygroundStatus(selectedAction);

  return (
    <Container className="w-full max-w-sm" gap="sm" type={CONTAINER_TYPE.STACK}>
      <Dropdown
        actions={actions}
        label="User actions"
        trigger={<Button variant={BUTTON_VARIANT.OUTLINE}>Actions</Button>}
      />
      <Text aria-live="polite" size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>
        {status}
      </Text>
    </Container>
  );
};

const getDropdownPlaygroundActions = (
  setSelectedAction: React.Dispatch<React.SetStateAction<string>>,
) => [
  {
    id: "edit",
    label: "Edit profile",
    onSelect: () => setSelectedAction("Edit profile selected"),
  },
  {
    id: "reset",
    label: "Reset password",
    onSelect: () => setSelectedAction("Reset password selected"),
  },
];

const getDropdownPlaygroundStatus = (selectedAction: string): string => {
  if (selectedAction.length > 0) return selectedAction;
  return "Choose a menu action to see its result.";
};

const BreakpointReadout = (): React.JSX.Element => {
  const breakpoint = useBreakpoint();

  return (
    <Text as={TEXT_AS.H2} size={TEXT_SIZE.LARGE}>
      {breakpoint}
    </Text>
  );
};

type PlaygroundOption = (typeof PLAYGROUND_OPTIONS)[number];

const getPlaygroundUserLabel = (user: PlaygroundUser): string => {
  return `${user.firstName} ${user.lastName}`;
};

const getPlaygroundUserId = (user: PlaygroundUser): number => user.id;

const PLAYGROUND_USER_OPTION_MAPPER: SelectFieldOptionMapper<
  PlaygroundUser,
  number
> = {
  label: getPlaygroundUserLabel,
  value: getPlaygroundUserId,
};

const PhoneNumberPlayground = (): React.JSX.Element => {
  const [value, setValue] = useState({
    countryCode: "+1",
    value: "4155550142",
  });
  return (
    <Input
      countryOptions={PLAYGROUND_PHONE_COUNTRIES}
      onValueChange={setValue}
      type={INPUT_TYPE.PHONE_NUMBER}
      value={value}
    />
  );
};

const SingleSelectPlayground = (): React.JSX.Element => {
  const [value, setValue] = useState<PlaygroundOption["value"] | undefined>(
    undefined,
  );
  return (
    <Select
      label="Role"
      onValueChange={setValue}
      options={PLAYGROUND_OPTIONS}
      type={SELECT_TYPE.SINGLE_SELECT}
      value={value}
    />
  );
};

const MultiSelectPlayground = (): React.JSX.Element => {
  const [value, setValue] = useState<PlaygroundOption["value"][]>([
    "principal",
    "teacher",
  ]);
  const handleValueChange = (
    nextValue: PlaygroundOption["value"] | readonly PlaygroundOption["value"][],
  ): void => {
    if (_isArray(nextValue)) setValue(nextValue);
  };
  return (
    <Select
      label="Roles"
      onValueChange={handleValueChange}
      options={PLAYGROUND_OPTIONS}
      type={SELECT_TYPE.MULTI_SELECT}
      value={value}
    />
  );
};

const AsyncSelectPlayground = (): React.JSX.Element => {
  const [value, setValue] = useState<number | undefined>(undefined);
  return (
    <Select
      fieldOptionMapper={PLAYGROUND_USER_OPTION_MAPPER}
      label="Find role"
      loadOptions={loadPlaygroundUsers}
      onValueChange={setValue}
      renderType={SELECT_RENDER_TYPE.ASYNC}
      type={SELECT_TYPE.SINGLE_SELECT}
      value={value}
    />
  );
};

const DialogPlayground = (): React.JSX.Element => {
  const [open, setOpen] = useState(false);
  return (
    <Dialog
      onOpenChange={setOpen}
      open={open}
      title="Review changes"
      trigger={<Button variant={BUTTON_VARIANT.OUTLINE}>Review changes</Button>}
    >
      <Text>Confirm before continuing.</Text>
    </Dialog>
  );
};

const BreadcrumbPlayground = (): React.JSX.Element => (
  <Breadcrumb
    items={[
      { href: "/", label: "Home" },
      { href: "/students", label: "Students" },
      { current: true, label: "Alex Morgan" },
    ]}
    label="Breadcrumb"
  />
);

const CountryPickerPlayground = (): React.JSX.Element => {
  const [value, setValue] = useState("US");
  const options = [
    { label: "United States", value: "US" },
    { label: "United Kingdom", value: "GB" },
    { label: "Canada", value: "CA" },
  ];
  return <CountryPicker label="Country" onValueChange={setValue} options={options} value={value} />;
};

const SidebarPlayground = (): React.JSX.Element => {
  const [collapsed, setCollapsed] = useState(false);
  const items = [
    { current: true, href: "/", icon: House, id: "home", label: "Overview" },
    { href: "/students", icon: Users, id: "students", label: "Students" },
    { href: "/settings", icon: Settings, id: "settings", label: "Settings" },
  ];
  return (
    <div className="w-full max-w-xs">
      <Sidebar
        collapsed={collapsed}
        expandLabel="Expand navigation"
        items={items}
        label="Example navigation"
        onToggle={() => setCollapsed((current) => !current)}
      />
    </div>
  );
};

export const PLAYGROUND_SCOPE = {
  Alert,
  Avatar,
  AVATAR_SIZE,
  Button,
  BUTTON_VARIANT,
  Card,
  CARD_TYPE,
  Container,
  CONTAINER_TYPE,
  Dialog,
  Dropdown,
  FormField,
  Form,
  Breadcrumb,
  BreadcrumbPlayground,
  Checkbox,
  Code,
  CopyButton,
  CountryPicker,
  CountryPickerPlayground,
  Icon,
  Link,
  Page,
  Separator,
  Sidebar,
  SidebarPlayground,
  Skeleton,
  Spinner,
  Theme,
  Tooltip,
  LibraryProvider,
  LocalizationProvider,
  Input,
  INPUT_DATE_RANGE_PRESET,
  INPUT_TYPE,
  Select,
  SELECT_RENDER_TYPE,
  SELECT_TYPE,
  Text,
  TEXT_AS,
  TEXT_SIZE,
  options: PLAYGROUND_OPTIONS,
  phoneCountries: PLAYGROUND_PHONE_COUNTRIES,
  BreakpointReadout,
  PhoneNumberPlayground,
  SingleSelectPlayground,
  MultiSelectPlayground,
  AsyncSelectPlayground,
  ButtonPlayground,
  DropdownPlayground,
  DialogPlayground,
  noop,
  useBreakpoint,
  House,
};
