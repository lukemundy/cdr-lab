import { useState } from "react";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { expectNoAxeViolations, expectTargetSize, expectVisibleFocus } from "../test/checks";
import { render } from "../test/render";
import { Checkbox } from "./checkbox";
import { Form } from "./form";

const checkbox = () => page.getByRole("checkbox", { name: "I have only one name" });

// Verifies: UI-0399
test("a checkbox is a native checkbox with its label, and the keyboard and a click change it", async () => {
  const container = render(<Checkbox label="I have only one name" name="oneName" />);

  await expect.element(checkbox()).not.toBeChecked();
  await userEvent.tab();
  expectVisibleFocus(checkbox().element());
  await userEvent.keyboard(" ");
  await expect.element(checkbox()).toBeChecked();

  await userEvent.click(page.getByText("I have only one name"));
  await expect.element(checkbox()).not.toBeChecked();
  expectTargetSize(checkbox().element().closest("label") ?? checkbox().element());
  await expectNoAxeViolations(container);
});

// Verifies: UI-0302, UI-0399
test("a checkbox has help text and an error message, connected to the checkbox", async () => {
  const container = render(
    <Checkbox
      label="I have only one name"
      name="oneName"
      description="Some people have no family name."
      error="Select this or enter a family name"
    />,
  );

  await expect.element(checkbox()).toHaveAttribute("aria-invalid", "true");
  await expect
    .element(checkbox())
    .toHaveAccessibleDescription(
      "Some people have no family name. Select this or enter a family name",
    );
  await expectNoAxeViolations(container);
});

function ControlledPage() {
  const [checked, setChecked] = useState(false);
  return (
    <>
      <Checkbox
        label="I have only one name"
        name="oneName"
        checked={checked}
        onChange={(event) => setChecked(event.currentTarget.checked)}
      />
      {!checked && <p>Family name shown</p>}
    </>
  );
}

test("a controlled checkbox gives its change to the page", async () => {
  render(<ControlledPage />);

  await userEvent.click(checkbox());

  await expect.element(page.getByText("Family name shown")).not.toBeInTheDocument();
});

// Verifies: UI-0305
test("in a form, a checked checkbox gives its value, and shows the error of its name", async () => {
  let sent: FormData | undefined;
  render(
    <Form
      label="Details"
      submitLabel="Save"
      cancel={<a href="#detail">Cancel</a>}
      onSubmit={async (data) => {
        sent = data;
        return {
          problem: { title: "Bad Request", detail: "Values are not valid." },
          fieldErrors: [{ pointer: "#/oneName", detail: "Select this or enter a family name" }],
        };
      }}
    >
      <Checkbox label="I have only one name" name="oneName" />
    </Form>,
  );

  await userEvent.click(checkbox());
  await userEvent.click(page.getByRole("button", { name: "Save" }));

  await expect
    .element(checkbox())
    .toHaveAccessibleDescription("Select this or enter a family name");
  expect(sent?.get("oneName")).toBe("on");
});
