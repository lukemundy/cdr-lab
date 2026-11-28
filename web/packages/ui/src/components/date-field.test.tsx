import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { expectNoAxeViolations, expectTargetSize, expectVisibleFocus } from "../test/checks";
import { render } from "../test/render";
import { DateField } from "./date-field";

// Verifies: UI-0302, UI-0398
test("a date field is a native date input with a label, help text and error, and the keyboard reaches it", async () => {
  const container = render(
    <DateField
      label="Date of birth"
      description="For example, 15 March 1990."
      error="Enter your date of birth"
      name="dateOfBirth"
      autoComplete="bday"
    />,
  );
  const field = page.getByLabelText("Date of birth");

  expect(field.element()).toHaveProperty("type", "date");
  await expect.element(field).toHaveAttribute("autocomplete", "bday");
  await expect.element(field).toHaveAttribute("aria-invalid", "true");
  await expect
    .element(field)
    .toHaveAccessibleDescription("For example, 15 March 1990. Enter your date of birth");
  await userEvent.tab();
  expectVisibleFocus(field.element());
  expectTargetSize(field.element());
  await expectNoAxeViolations(container);
});

// Verifies: UI-0398
test("the value of a date field has the form YYYY-MM-DD", async () => {
  render(<DateField label="Date of birth" name="dateOfBirth" />);
  const field = page.getByLabelText("Date of birth");

  await userEvent.fill(field, "1990-03-15");

  await expect.element(field).toHaveValue("1990-03-15");
});
