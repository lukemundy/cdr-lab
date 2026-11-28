import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { expectNoAxeViolations, expectTargetSize, expectVisibleFocus } from "../test/checks";
import { render } from "../test/render";
import { Form } from "./form";
import { RadioGroup } from "./radio-group";

const periods = [
  { value: "30", label: "1 month" },
  { value: "90", label: "3 months" },
  { value: "365", label: "12 months" },
];

const radio = (name: string) => page.getByRole("radio", { name });

// Verifies: UI-0403
test("a radio group is a fieldset with a legend, a radio for each option and no selected option", async () => {
  const container = render(<RadioGroup label="Sharing period" name="period" options={periods} />);

  const fieldset = page.getByRole("group", { name: "Sharing period" });
  await expect.element(fieldset).toBeVisible();
  expect(fieldset.element().tagName).toBe("FIELDSET");
  expect(fieldset.getByRole("radio").elements()).toHaveLength(3);
  expect(
    fieldset
      .getByRole("radio")
      .elements()
      .filter((r) => r instanceof HTMLInputElement && r.checked),
  ).toEqual([]);
  await expectNoAxeViolations(container);
});

// Verifies: UI-0403
test("the group has one help text and one error message, and the screen reader reads them for the group", async () => {
  const container = render(
    <RadioGroup
      label="Sharing period"
      name="period"
      options={periods}
      description="Select how long we can collect your data."
      error="Select how long you want to share your data"
    />,
  );

  await expect
    .element(page.getByRole("group", { name: "Sharing period" }))
    .toHaveAccessibleDescription(
      "Select how long we can collect your data. Select how long you want to share your data",
    );
  await expect.element(radio("1 month")).toHaveAccessibleDescription("");
  await expectNoAxeViolations(container);
});

test("the default value is selected, and a click on a label selects its option only", async () => {
  const changes: string[] = [];
  render(
    <RadioGroup
      label="Sharing period"
      name="period"
      options={periods}
      defaultValue="90"
      onChange={(event) => changes.push(event.currentTarget.value)}
    />,
  );

  await expect.element(radio("3 months")).toBeChecked();
  await page.getByText("12 months", { exact: true }).click();

  await expect.element(radio("12 months")).toBeChecked();
  await expect.element(radio("3 months")).not.toBeChecked();
  expect(changes).toEqual(["365"]);
});

// Verifies: UI-0201, UI-0202
test("the keyboard reaches the group with a visible focus, and an arrow key selects the next option", async () => {
  render(<RadioGroup label="Sharing period" name="period" options={periods} />);

  await userEvent.tab();
  expectVisibleFocus(radio("1 month").element());
  await userEvent.keyboard("{ArrowDown}");
  await expect.element(radio("3 months")).toBeChecked();
});

// Verifies: UI-0094
test("each radio with its label is a target of 24 by 24 CSS px or more", () => {
  render(<RadioGroup label="Sharing period" name="period" options={periods} />);

  for (const { label } of periods) {
    const target = radio(label).element().closest("label");
    if (!target) throw new Error(`no label for ${label}`);
    expectTargetSize(target);
  }
});

// Verifies: UI-0305, UI-0403
test("in a form, the group gives the selected value, and a link of the error summary goes to the first option", async () => {
  let got: FormData | undefined;
  render(
    <Form
      label="Consent"
      submitLabel="I agree"
      cancel={<a href="#home">Cancel</a>}
      onSubmit={(data) => {
        got = data;
        return Promise.resolve({
          problem: { title: "Values in the request are not valid" },
          fieldErrors: [
            { pointer: "#/period", detail: "Select how long you want to share your data" },
          ],
        });
      }}
    >
      <RadioGroup label="Sharing period" name="period" options={periods} />
    </Form>,
  );

  await page.getByRole("button", { name: "I agree" }).click();

  await expect.poll(() => got?.get("period")).toBeNull();
  await expect
    .element(page.getByRole("group", { name: "Sharing period" }))
    .toHaveAccessibleDescription("Select how long you want to share your data");
  await page
    .getByRole("alert")
    .getByRole("link", { name: "Select how long you want to share your data" })
    .click();
  await expect.poll(() => document.activeElement).toBe(radio("1 month").element());
});
