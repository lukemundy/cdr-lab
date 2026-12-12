import { expectNoAxeViolations } from "@cdr-lab/ui/test/checks";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { MemberDetails } from "./api/client";
import {
  http,
  narrowWidth,
  renderApp,
  savedDetails,
  serveNoMemberDetails,
  serveSession,
  worker,
} from "./test/app";

const main = () => page.getByRole("main");
const field = (name: string) => main().getByLabelText(name, { exact: true });

// fillDetails enters a valid invented value in each field.
async function fillDetails() {
  await userEvent.fill(field("Given names"), "Alex");
  await userEvent.fill(field("Family name"), "Citizen");
  await userEvent.fill(field("Date of birth"), "1990-03-15");
  await userEvent.fill(field("Mobile number"), "0412 345 678");
  await userEvent.fill(field("Street number"), "12");
  await userEvent.fill(field("Street name"), "Example Street");
  await userEvent.fill(field("Suburb"), "Sampletown");
  await userEvent.selectOptions(field("State or territory"), "NSW");
  await userEvent.fill(field("Postcode"), "2000");
}

function recordSave(status = 204) {
  const sent: MemberDetails[] = [];
  worker.use(
    http.put("/api/member-details", async ({ request, response }) => {
      sent.push(await request.json());
      if (status === 204) {
        worker.use(
          http.get("/api/member-details", ({ response: reply }) => reply(200).json(sent[0]!)),
        );
        return response(204).empty();
      }
      return response(400).json({
        type: "https://github.com/lukemundy/cdr-lab/blob/main/pkg/platform/problem/DESIGN.md#prob-0002",
        title: "Values in the request are not valid",
        status: 400,
        detail: "Check the values that have an error.",
        errors: [
          { pointer: "#/dateOfBirth", detail: "You must be 18 or older to be a member" },
          {
            pointer: "#/streetNumber",
            detail:
              "Enter the address where you live. A PO Box, GPO Box, Locked Bag or Private Bag is not a residential address",
          },
        ],
      });
    }),
  );
  return sent;
}

// Verifies: DR-0321, DR-0409
test("a member with no details sees the member details page in place of the home page", async () => {
  serveSession();
  serveNoMemberDetails();

  const router = renderApp("/home");

  await expect.element(page.getByRole("heading", { level: 1, name: "Your details" })).toBeVisible();
  expect(router.state.location.pathname).toBe("/member-details");
});

// Verifies: DR-0412
test("the member details page needs a session", async () => {
  renderApp("/member-details");

  await expect.element(page.getByRole("heading", { level: 1, name: "Sign in" })).toBeVisible();
});

// Verifies: DR-0320, DR-0323, DR-0343
test("the page has the collection notice before the fields, and each field has its autocomplete token", async () => {
  serveSession();
  serveNoMemberDetails();
  renderApp("/member-details");

  const notice = main().getByRole("region", { name: "Why we ask for your details" });
  await expect
    .element(notice.getByText("Fernleaf collects your name, date of birth", { exact: false }))
    .toBeVisible();
  await expect
    .element(
      notice.getByText("If you do not give your details, you cannot use Fernleaf.", {
        exact: false,
      }),
    )
    .toBeVisible();
  await expect
    .element(notice.getByRole("link", { name: "privacy policy" }))
    .toHaveAttribute("href", "/privacy-policy");
  const form = main().getByRole("form", { name: "Your details" });
  expect(
    notice.element().compareDocumentPosition(form.element()) & Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();

  const tokens = {
    "Given names": "given-name",
    "Family name": "family-name",
    "Date of birth": "bday",
    "Mobile number": "tel",
    "Unit (optional)": "address-line2",
    "Street name": "address-line1",
    Suburb: "address-level2",
    "State or territory": "address-level1",
    Postcode: "postal-code",
  };
  await expect.element(field("Given names")).toBeVisible();
  const given = Object.fromEntries(
    Object.keys(tokens).map((label) => [
      label,
      field(label).element().getAttribute("autocomplete"),
    ]),
  );
  expect(given).toEqual(tokens);
  await expect.element(field("Mobile number")).toHaveAttribute("type", "tel");
  await expect.element(field("Date of birth")).toHaveAttribute("type", "date");
  expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(narrowWidth);
  await expectNoAxeViolations(document.documentElement);
});

// Verifies: DR-0320, DR-0409
test("the first save sends the details and shows the home page", async () => {
  serveSession();
  serveNoMemberDetails();
  const sent = recordSave();
  const router = renderApp("/member-details");

  await fillDetails();
  await userEvent.click(page.getByRole("button", { name: "Save details" }));

  await expect.element(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();
  expect(router.state.location.pathname).toBe("/home");
  expect(sent).toEqual([
    {
      givenNames: "Alex",
      familyName: "Citizen",
      oneName: false,
      dateOfBirth: "1990-03-15",
      mobileNumber: "0412 345 678",
      unit: "",
      streetNumber: "12",
      streetName: "Example Street",
      suburb: "Sampletown",
      state: "NSW",
      postcode: "2000",
    },
  ]);
});

// Verifies: DR-0325
test("with I have only one name, the page hides the family name and sends an empty family name", async () => {
  serveSession();
  serveNoMemberDetails();
  const sent = recordSave();
  renderApp("/member-details");

  await fillDetails();
  await userEvent.click(main().getByRole("checkbox", { name: "I have only one name" }));

  await expect.element(field("Family name")).not.toBeInTheDocument();
  await userEvent.click(page.getByRole("button", { name: "Save details" }));
  await expect.element(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();
  expect(sent[0]).toMatchObject({ familyName: "", oneName: true });
});

// Verifies: DR-0344
test("a refusal shows each error at its field and in the error summary", async () => {
  serveSession();
  serveNoMemberDetails();
  recordSave(400);
  renderApp("/member-details");

  await fillDetails();
  await userEvent.click(page.getByRole("button", { name: "Save details" }));

  const summary = page.getByRole("alert");
  await expect.element(summary.getByRole("heading", { name: "There is a problem" })).toBeVisible();
  await expect
    .element(summary.getByRole("link", { name: "You must be 18 or older to be a member" }))
    .toBeVisible();
  await expect
    .element(field("Date of birth"))
    .toHaveAccessibleDescription("You must be 18 or older to be a member");
  await expect.element(field("Street number")).toHaveAttribute("aria-invalid", "true");
  await expectNoAxeViolations(document.documentElement);
});

// Verifies: DR-0342
test("a postcode that does not agree with the state shows a warning, and the member can save", async () => {
  serveSession();
  serveNoMemberDetails();
  const sent = recordSave();
  renderApp("/member-details");

  await fillDetails();
  await userEvent.fill(field("Postcode"), "5000");

  const warning =
    "Check your postcode. A postcode in NSW does not usually start with 5. If it is correct, you can save it.";
  await expect.element(main().getByText(warning)).toBeVisible();
  await expect.element(field("Postcode")).not.toHaveAttribute("aria-invalid");
  await expectNoAxeViolations(document.documentElement);

  await userEvent.selectOptions(field("State or territory"), "SA");
  await expect.element(main().getByText(warning)).not.toBeInTheDocument();
  await userEvent.selectOptions(field("State or territory"), "NSW");

  await userEvent.click(page.getByRole("button", { name: "Save details" }));
  await expect.element(page.getByRole("heading", { level: 1, name: "Your banks" })).toBeVisible();
  expect(sent[0]).toMatchObject({ state: "NSW", postcode: "5000" });
});

// Verifies: DR-0322, DR-0221
test("a member opens the member details page from the header, sees the saved details and corrects them", async () => {
  serveSession();
  const sent = recordSave();
  renderApp("/home");

  await userEvent.click(page.getByRole("banner").getByRole("link", { name: "Your details" }));

  await expect.element(field("Given names")).toHaveValue(savedDetails.givenNames);
  await expect.element(field("Mobile number")).toHaveValue(savedDetails.mobileNumber);
  await expect.element(field("State or territory")).toHaveValue("NSW");
  await userEvent.fill(field("Suburb"), "Othertown");
  await userEvent.click(page.getByRole("button", { name: "Save details" }));

  await expect.element(main().getByText("We saved your details.")).toBeVisible();
  expect(sent[0]).toMatchObject({ suburb: "Othertown", mobileNumber: "+61412345678" });
});
