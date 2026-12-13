import { useId, type ComponentProps, type ReactNode } from "react";

import { cn } from "../lib/cn";
import { focusRing } from "../lib/focus";
import { useFormBinding } from "../lib/form-context";

export type CheckboxProps = Omit<ComponentProps<"input">, "type" | "className" | "children"> & {
  label: string;
  description?: ReactNode;
  // In a form, the checkbox also receives the error for its name.
  error?: string | undefined;
  className?: string | undefined;
};

// A form submits the value "on" when the checkbox is checked, and no value when it is not.
export function Checkbox({ label, description, error, className, id, ...props }: CheckboxProps) {
  const generated = useId();
  const binding = useFormBinding(props.name, error, id);
  const controlId = binding.id ?? generated;
  const descriptionId = `${controlId}-description`;
  const errorId = `${controlId}-error`;
  const describedBy = [description && descriptionId, binding.error && errorId]
    .filter(Boolean)
    .join(" ");

  return (
    <div className={cn("flex flex-col gap-1", className)}>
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
      <label className="flex min-h-6 w-fit min-w-6 items-center gap-2 text-sm text-fg has-disabled:opacity-50">
        <input
          type="checkbox"
          id={controlId}
          aria-describedby={describedBy || undefined}
          aria-invalid={binding.error ? true : undefined}
          className={cn("size-4 accent-primary disabled:cursor-not-allowed", focusRing)}
          {...props}
        />
        {label}
      </label>
    </div>
  );
}
