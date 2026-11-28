import { Field } from "@base-ui/react/field";
import { useState, type ComponentProps, type ReactNode } from "react";

import { cn } from "../lib/cn";
import { focusRing } from "../lib/focus";
import { useFormBinding } from "../lib/form-context";

// From the shadcn/ui registry 4.22.1, style base-nova, items input and textarea, changed to the semantic tokens.
export const controlClasses = cn(
  "w-full min-w-0 rounded-md border border-border-strong bg-surface px-control-x text-sm text-fg",
  "aria-invalid:border-danger-fg disabled:cursor-not-allowed disabled:opacity-50",
  focusRing,
);

export type FormFieldProps = {
  label: string;
  description?: ReactNode;
  // A text that the UI shows when a value is possibly a mistake, but not an error. The field stays valid.
  warning?: string | undefined;
  // An error from the app or from the server for the value. The field is invalid while it is set. In a form, the
  // field also gets the error of its name from the server.
  error?: string | undefined;
  disabled?: boolean | undefined;
  className?: string | undefined;
  // One Base UI Field control, for example TextField, TextArea or FileInput.
  children: ReactNode;
};

export function FormField({
  label,
  description,
  warning,
  error,
  disabled,
  className,
  children,
}: FormFieldProps) {
  const invalid = Boolean(error);
  return (
    <Field.Root
      invalid={invalid}
      disabled={disabled}
      className={cn("flex flex-col gap-1", className)}
    >
      <Field.Label className="text-sm font-medium text-fg">{label}</Field.Label>
      {description && (
        <Field.Description className="text-sm text-fg-muted">{description}</Field.Description>
      )}
      {warning && (
        <Field.Description className="rounded-md border border-warning-border bg-warning-bg px-2 py-1 text-sm font-medium text-warning-fg">
          {warning}
        </Field.Description>
      )}
      <Field.Error match={invalid} className="text-sm font-medium text-danger-fg">
        {error}
      </Field.Error>
      {children}
    </Field.Root>
  );
}

type FieldTextProps = Omit<FormFieldProps, "children">;

export type TextFieldProps = FieldTextProps &
  Omit<ComponentProps<"input">, "type" | "className" | "disabled"> & {
    type?: "text" | "email" | "url" | "password" | "tel";
  };

export function TextField({
  label,
  description,
  warning,
  error,
  disabled,
  className,
  type = "text",
  id,
  ...props
}: TextFieldProps) {
  const binding = useFormBinding(props.name, error, id);
  return (
    <FormField
      label={label}
      description={description}
      warning={warning}
      error={binding.error}
      disabled={disabled}
      className={className}
    >
      <Field.Control
        type={type}
        className={cn(controlClasses, "h-control")}
        id={binding.id}
        {...props}
      />
    </FormField>
  );
}

export type PasswordFieldProps = FieldTextProps &
  Omit<ComponentProps<"input">, "type" | "className" | "disabled"> & {
    autoComplete: "new-password" | "current-password";
  };

// The control after the field shows the password as text, so that the user can check it
// (web/packages/ui/design/forms-and-dialogs.md).
export function PasswordField({
  label,
  description,
  error,
  disabled,
  className,
  id,
  ...props
}: PasswordFieldProps) {
  const binding = useFormBinding(props.name, error, id);
  const [shown, setShown] = useState(false);
  return (
    <FormField
      label={label}
      description={description}
      error={binding.error}
      disabled={disabled}
      className={className}
    >
      <div className="flex gap-2">
        <Field.Control
          type={shown ? "text" : "password"}
          autoCapitalize="none"
          spellCheck={false}
          className={cn(controlClasses, "h-control")}
          id={binding.id}
          {...props}
        />
        <button
          type="button"
          aria-pressed={shown}
          aria-controls={binding.id}
          disabled={disabled}
          onClick={() => setShown((value) => !value)}
          className={cn(
            "h-control shrink-0 cursor-pointer rounded-md border border-border-strong bg-secondary px-control-x",
            "text-sm font-medium text-fg hover:bg-surface",
            focusRing,
          )}
        >
          Show password
        </button>
      </div>
    </FormField>
  );
}

export type TextAreaProps = FieldTextProps &
  Omit<ComponentProps<"textarea">, "className" | "disabled"> & {
    monospace?: boolean;
  };

export function TextArea({
  label,
  description,
  error,
  disabled,
  className,
  monospace = false,
  rows = 6,
  id,
  ...props
}: TextAreaProps) {
  const binding = useFormBinding(props.name, error, id);
  return (
    <FormField
      label={label}
      description={description}
      error={binding.error}
      disabled={disabled}
      className={className}
    >
      <Field.Control
        id={binding.id}
        render={
          <textarea
            rows={rows}
            className={cn(controlClasses, "py-2", monospace && "font-mono text-xs")}
            {...props}
          />
        }
      />
    </FormField>
  );
}

export type SelectOption = { value: string; label: string };

export type SelectProps = FieldTextProps &
  Omit<ComponentProps<"select">, "className" | "disabled" | "children" | "multiple"> & {
    options: readonly SelectOption[];
    // The text of an empty first option, so that the user and not the UI chooses the value.
    placeholder?: string | undefined;
  };

export function Select({
  label,
  description,
  warning,
  error,
  disabled,
  className,
  options,
  placeholder,
  id,
  ...props
}: SelectProps) {
  const binding = useFormBinding(props.name, error, id);
  return (
    <FormField
      label={label}
      description={description}
      warning={warning}
      error={binding.error}
      disabled={disabled}
      className={className}
    >
      <Field.Control
        id={binding.id}
        render={
          <select className={cn(controlClasses, "h-control")} {...props}>
            {placeholder !== undefined && <option value="">{placeholder}</option>}
            {options.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </select>
        }
      />
    </FormField>
  );
}
