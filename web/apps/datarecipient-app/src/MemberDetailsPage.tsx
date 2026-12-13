import { Checkbox } from "@cdr-lab/ui/checkbox";
import { DateField } from "@cdr-lab/ui/date-field";
import { Fieldset } from "@cdr-lab/ui/fieldset";
import { Form, type FormRefusal } from "@cdr-lab/ui/form";
import { Select, TextField } from "@cdr-lab/ui/form-field";
import { Link as TextLink } from "@cdr-lab/ui/link";
import { ErrorState, LoadingState } from "@cdr-lab/ui/states";
import { textOf } from "@cdr-lab/web-platform/form-values";
import { refusalOf } from "@cdr-lab/web-platform/problem";
import { useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { type MemberDetails, saveMemberDetails } from "./api/client";
import { useBrand, usePageTitle } from "./brand";
import { postcodeWarning } from "./postcode";
import { memberDetailsKey, useMemberDetails } from "./session";

const states = [
  { value: "ACT", label: "Australian Capital Territory" },
  { value: "NSW", label: "New South Wales" },
  { value: "NT", label: "Northern Territory" },
  { value: "QLD", label: "Queensland" },
  { value: "SA", label: "South Australia" },
  { value: "TAS", label: "Tasmania" },
  { value: "VIC", label: "Victoria" },
  { value: "WA", label: "Western Australia" },
];

// services/datarecipient/design/sign-up.md, DR-0320 to DR-0344. The server checks each value. The page shows only
// the postcode warning, which never refuses (DR-0342).
export function MemberDetailsPage() {
  usePageTitle("Your details");
  const details = useMemberDetails();

  if (details.isPending) return <LoadingState label="Loading" />;
  if (details.isError) {
    return (
      <div className="app-page">
        <ErrorState
          problem={{
            title: "We couldn't load your details",
            detail: "Try again in a few minutes.",
          }}
        />
      </div>
    );
  }
  return <MemberDetailsForm saved={details.data} />;
}

function MemberDetailsForm({ saved }: { saved: MemberDetails | null }) {
  const { name } = useBrand();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const [oneName, setOneName] = useState(saved?.oneName ?? false);
  const [state, setState] = useState(saved?.state ?? "");
  const [postcode, setPostcode] = useState(saved?.postcode ?? "");
  const [corrected, setCorrected] = useState(false);

  async function submit(data: FormData): Promise<FormRefusal | undefined> {
    const values: MemberDetails = {
      givenNames: textOf(data, "givenNames"),
      familyName: oneName ? "" : textOf(data, "familyName"),
      oneName,
      dateOfBirth: textOf(data, "dateOfBirth"),
      mobileNumber: textOf(data, "mobileNumber"),
      unit: textOf(data, "unit"),
      streetNumber: textOf(data, "streetNumber"),
      streetName: textOf(data, "streetName"),
      suburb: textOf(data, "suburb"),
      state: textOf(data, "state"),
      postcode: textOf(data, "postcode"),
    };
    setCorrected(false);
    try {
      await saveMemberDetails(values);
    } catch (error) {
      return refusalOf(error);
    }
    await queryClient.invalidateQueries({ queryKey: memberDetailsKey });
    if (saved === null) {
      await navigate({ to: "/home" });
    } else {
      setCorrected(true);
    }
    return undefined;
  }

  return (
    <div className="app-page">
      <h1>Your details</h1>
      {corrected && <output className="app-notice">We saved your details.</output>}
      <section aria-labelledby="collection-notice">
        <h2 id="collection-notice">Why we ask for your details</h2>
        <p>
          {name} collects your name, date of birth, mobile number and residential address. We use
          them to identify you, and to connect your bank accounts when you ask us to. You must be 18
          or older to connect a bank.
        </p>
        <p>
          If you don&apos;t give your details, you can&apos;t use {name}. You can correct them on
          this page at any time. Our{" "}
          <TextLink render={<Link to="/privacy-policy" />}>privacy policy</TextLink> explains how we
          manage them and how to make a complaint.
        </p>
      </section>
      <Form
        label="Your details"
        submitLabel="Save details"
        cancel={<Link to="/home" />}
        onSubmit={submit}
      >
        <TextField
          label="Given names"
          name="givenNames"
          autoComplete="given-name"
          defaultValue={saved?.givenNames}
        />
        <Checkbox
          label="I have only one name"
          name="oneName"
          checked={oneName}
          onChange={(event) => setOneName(event.currentTarget.checked)}
        />
        {!oneName && (
          <TextField
            label="Family name"
            name="familyName"
            autoComplete="family-name"
            defaultValue={saved?.familyName}
          />
        )}
        <DateField
          label="Date of birth"
          name="dateOfBirth"
          autoComplete="bday"
          defaultValue={saved?.dateOfBirth}
        />
        <TextField
          label="Mobile number"
          name="mobileNumber"
          type="tel"
          autoComplete="tel"
          description="An Australian mobile number, for example 0412 345 678."
          defaultValue={saved?.mobileNumber}
        />
        <Fieldset legend="Residential address">
          <p>The address where you live. A PO Box isn&apos;t a residential address.</p>
          <TextField
            label="Unit (optional)"
            name="unit"
            autoComplete="address-line2"
            defaultValue={saved?.unit}
          />
          <TextField label="Street number" name="streetNumber" defaultValue={saved?.streetNumber} />
          <TextField
            label="Street name"
            name="streetName"
            autoComplete="address-line1"
            defaultValue={saved?.streetName}
          />
          <TextField
            label="Suburb"
            name="suburb"
            autoComplete="address-level2"
            defaultValue={saved?.suburb}
          />
          <Select
            label="State or territory"
            name="state"
            autoComplete="address-level1"
            options={states}
            placeholder="Select your state or territory"
            defaultValue={saved?.state ?? ""}
            // The field's control replaces a select's change handler, but not an input handler.
            onInput={(event) => setState(event.currentTarget.value)}
          />
          <TextField
            label="Postcode"
            name="postcode"
            autoComplete="postal-code"
            inputMode="numeric"
            warning={postcodeWarning(state, postcode)}
            defaultValue={saved?.postcode}
            onChange={(event) => setPostcode(event.currentTarget.value)}
          />
        </Fieldset>
      </Form>
    </div>
  );
}
