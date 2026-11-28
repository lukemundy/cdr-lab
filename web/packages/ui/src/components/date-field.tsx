import { Field } from "@base-ui/react/field";
import type { ComponentProps } from "react";

import { cn } from "../lib/cn";
import { useFormBinding } from "../lib/form-context";
import { controlClasses, FormField, type FormFieldProps } from "./form-field";

export type DateFieldProps = Omit<FormFieldProps, "children"> &
  Omit<ComponentProps<"input">, "type" | "className" | "disabled">;

// A native date control. Its value is a date with no time and no time zone, in the form YYYY-MM-DD.
export function DateField({
  label,
  description,
  warning,
  error,
  disabled,
  className,
  id,
  ...props
}: DateFieldProps) {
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
        type="date"
        className={cn(controlClasses, "h-control w-auto")}
        id={binding.id}
        {...props}
      />
    </FormField>
  );
}
