import { useId, type ChangeEvent, type ReactNode } from "react";

import { cn } from "../lib/cn";
import { focusRing } from "../lib/focus";
import { useFormBinding } from "../lib/form-context";

export type RadioOption = { value: string; label: string };

export type RadioGroupProps = {
  // The legend of the group.
  label: string;
  name: string;
  options: readonly RadioOption[];
  // With no default value, no option is selected (design/forms-and-dialogs.md, UI-0403).
  defaultValue?: string | undefined;
  description?: ReactNode;
  // An error from the app or from the server for the value. In a form, the group also receives the error for its name.
  error?: string | undefined;
  onChange?: ((event: ChangeEvent<HTMLInputElement>) => void) | undefined;
  className?: string | undefined;
};

// The same structure as CheckboxGroup: the id of the group is the id of its first option.
export function RadioGroup({
  label,
  name,
  options,
  defaultValue,
  description,
  error,
  onChange,
  className,
}: RadioGroupProps) {
  const generated = useId();
  const binding = useFormBinding(name, error, undefined);
  const id = binding.id ?? generated;
  const descriptionId = `${id}-description`;
  const errorId = `${id}-error`;
  const describedBy = [description && descriptionId, binding.error && errorId]
    .filter(Boolean)
    .join(" ");

  return (
    <fieldset
      aria-describedby={describedBy || undefined}
      className={cn("flex flex-col gap-1", className)}
    >
      <legend className="mb-1 text-sm font-medium text-fg">{label}</legend>
      {description && (
        <p id={descriptionId} className="text-sm text-fg-muted">
          {description}
        </p>
      )}
      {binding.error && (
        <p id={errorId} className="text-sm font-medium text-danger-fg">
          {binding.error}
        </p>
      )}
      {options.map((option, i) => (
        <label
          key={option.value}
          className="flex min-h-6 w-fit min-w-6 items-center gap-2 text-sm text-fg"
        >
          <input
            type="radio"
            id={i === 0 ? id : `${id}-${i}`}
            name={name}
            value={option.value}
            defaultChecked={defaultValue === option.value}
            onChange={onChange}
            className={cn("size-4 accent-primary", focusRing)}
          />
          {option.label}
        </label>
      ))}
    </fieldset>
  );
}
