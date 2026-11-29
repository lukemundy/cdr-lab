import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { useBrand, usePageTitle } from "./brand";
import { withdrawalConsequences } from "./withdrawal";

// The policies are invented text for a demonstration brand (services/datarecipient/design/web-app.md, DR-0226 to
// DR-0228). They agree with the specification of the data recipient: no outsourced service provider, no sponsor, no CDR
// representative, no disclosure, no de-identification and a deletion of all redundant data.

function Policy({ title, children }: { title: string; children: ReactNode }) {
  usePageTitle(title);
  const { name } = useBrand();

  return (
    <article className="app-page policy">
      <h1>{title}</h1>
      <p className="policy-demonstration">
        {name} is a demonstration and not a real service. This policy is invented text. Give only
        invented details.
      </p>
      {children}
    </article>
  );
}

export function PrivacyPolicyPage() {
  const { name, contactEmail: contact } = useBrand();

  return (
    <Policy title="Privacy policy">
      <p>
        This policy tells you how {name} manages your personal information. Our{" "}
        <Link to="/cdr-policy">CDR policy</Link> tells you how we manage the data that we get from
        your banks under the Consumer Data Right.
      </p>

      <h2>The personal information that we collect</h2>
      <p>
        When you become a member, we collect your email address, your password, your given names and
        family name, your date of birth, your mobile number and your residential address.
      </p>

      <h2>How we collect and keep it</h2>
      <p>
        We collect it only from you, in the app. We keep it in our database, and we keep your
        password only as a hash.
      </p>

      <h2>Why we collect it</h2>
      <p>
        We use it to identify you, to sign you in, to send you emails about your membership, and to
        connect your bank accounts when you ask us to. We do not use it for marketing, and we do not
        sell it.
      </p>

      <h2>See and correct your information</h2>
      <p>
        You can see and correct your details on your member details page at any time. To ask for a
        copy of all the information that we keep about you, send an email to {contact}.
      </p>

      <h2>Make a complaint</h2>
      <p>
        Send an email to {contact} and tell us what went wrong. We reply within 1 business day, and
        we give you our answer within 30 days. If you are not satisfied with our answer, you can
        complain to the Office of the Australian Information Commissioner.
      </p>

      <h2>Disclosure to other countries</h2>
      <p>We do not disclose your personal information to anyone outside Australia.</p>
    </Policy>
  );
}

export function CdrPolicyPage() {
  const { name, contactEmail: contact } = useBrand();

  return (
    <Policy title="CDR policy">
      <p>
        This policy tells you how {name} manages the data that we get from your banks under the
        Consumer Data Right (CDR). Our <Link to="/privacy-policy">privacy policy</Link> tells you
        how we manage your other personal information.
      </p>

      <h2>The data that we collect and why</h2>
      <p>
        With your consent, we collect the details and the balances of your bank accounts, and the
        transactions of the accounts if you choose. We use the data only to show your accounts to
        you in the app. We keep it in our database.
      </p>

      <h2>Who we share it with</h2>
      <p>
        We do not disclose your CDR data to anyone, in Australia or in other countries. We have no
        outsourced service providers, no sponsors and no CDR representatives. We do not use your
        data for research.
      </p>

      <h2>Stop sharing</h2>
      <p>
        You can withdraw your consent at any time, in one of two ways. Select Stop sharing on the
        Data sharing page of the app, or send an email to {contact} and tell us which bank. We give
        effect to an email as soon as we can, and within 2 business days.
      </p>
      <p>When you withdraw a consent:</p>
      <ul>
        {withdrawalConsequences.map((consequence) => (
          <li key={consequence}>{consequence}</li>
        ))}
      </ul>

      <h2>When we delete your data</h2>
      <p>
        When a consent ends, we delete the data that we collected with it within 1 hour. We do not
        de-identify your data. We delete all data that we no longer need, so you do not need to ask
        us to delete it.
      </p>

      <h2>See and correct your data</h2>
      <p>
        You can see your CDR data in the app. Your bank holds the original data, so ask your bank to
        correct it. When your bank corrects it, we get the correct data at our next collection.
      </p>

      <h2>Ask for copies of your records</h2>
      <p>
        You can ask us for copies of the records of your consents and of our collections of your
        data, at no cost. Send an email to {contact}.
      </p>

      <h2>Make a complaint</h2>
      <p>
        You can make a complaint at any time. Send an email to {contact} with your name, your email
        address and what went wrong. We reply within 1 business day. We look at what happened, and
        we give you our answer within 30 days. If we made a mistake, we tell you how we will fix it.
      </p>
      <p>
        If you are not satisfied with our answer, you can ask us to review it, or you can complain
        to the Office of the Australian Information Commissioner. A real data recipient also names
        its external dispute resolution scheme here. {name} is a demonstration, so it has none.
      </p>

      <h2>Notifications</h2>
      <p>
        A real data recipient notifies you when you give, change or stop a consent. At the moment,
        {name} does not send these notifications.
      </p>
    </Policy>
  );
}
