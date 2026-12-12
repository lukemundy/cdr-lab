// The stylesheets of the app (main.tsx), so that the checks see the pages as a browser shows them.
import "@cdr-lab/ui/consumer.css";
import "../app.css";

import { AppShell } from "@cdr-lab/web-platform/shell";
import { createTestQueryClient } from "@cdr-lab/web-platform/test/shell";
import { render } from "@cdr-lab/ui/test/render";
import { createMemoryHistory } from "@tanstack/react-router";
import { setupWorker } from "msw/browser";
import { createOpenApiHttp } from "openapi-msw";
import { afterEach, beforeAll, beforeEach, expect } from "vitest";
import { page } from "vitest/browser";

import type { Brand, MemberDetails } from "../api/client";
import type { paths } from "../api/schema.gen";
import { createAppRouter } from "../router";

export const http = createOpenApiHttp<paths>();

export function serveBrand(brand: Brand) {
  worker.use(http.get("/api/brand", ({ response }) => response(200).json(brand)));
}

// Invented member details, as the data recipient gives them.
export const savedDetails: MemberDetails = {
  givenNames: "Alex",
  familyName: "Citizen",
  oneName: false,
  dateOfBirth: "1990-03-15",
  mobileNumber: "+61412345678",
  unit: "",
  streetNumber: "12",
  streetName: "Example Street",
  suburb: "Sampletown",
  state: "NSW",
  postcode: "2000",
};

// The brand, the session and the member details are initial handlers, so that a test can give a different one with
// worker.use. The browser has no session at the start of each test. A member of a session has the member details.
export const worker = setupWorker(
  http.get("/api/brand", ({ response }) =>
    response(200).json({ brandName: "Fernleaf", photos: [], contactEmail: "cdr@fernleaf.test" }),
  ),
  http.get("/api/session", ({ response }) =>
    response(403).json({
      type: "about:blank",
      title: "Forbidden",
      status: 403,
      detail: "Sign in to see this page.",
    }),
  ),
  http.get("/api/member-details", ({ response }) => response(200).json(savedDetails)),
  http.get("/api/connections", ({ response }) => response(200).json({ connections: [] })),
);

export function serveSession() {
  worker.use(http.get("/api/session", ({ response }) => response(204).empty()));
}

export function serveNoMemberDetails() {
  worker.use(
    http.get("/api/member-details", ({ response }) =>
      response(404).json({
        type: "about:blank",
        title: "Not Found",
        status: 404,
        detail: "You have not given your details.",
      }),
    ),
  );
}

// services/datarecipient/design/web-app.md, DR-0217: each page has no horizontal scroll at 320 CSS px.
export const narrowWidth = 320;
export const wideWidth = 1280;

// No worker.stop() after the file: in Firefox, it also stops the mocks of the next test file.
beforeAll(async () => {
  await worker.start({ quiet: true });
});
beforeEach(async () => {
  await page.viewport(narrowWidth, 640);
});
afterEach(() => {
  worker.resetHandlers();
  for (const link of document.head.querySelectorAll("link[data-brand]")) link.remove();
});

export function renderApp(url: string) {
  const router = createAppRouter(createMemoryHistory({ initialEntries: [url] }));
  render(<AppShell router={router} queryClient={createTestQueryClient()} />);
  return router;
}

// The stylesheet, the logo, the brand name and the photos of each preset brand, as the data recipient serves them
// (services/datarecipient/internal/adapter/branddir/golden_test.go writes the stylesheets).
const brandStyles = import.meta.glob<string>(
  "../../../../../services/datarecipient/internal/adapter/branddir/testdata/brands/*.css",
  { query: "?url", import: "default", eager: true },
);
const logos = import.meta.glob<string>("../../../../../services/datarecipient/brands/*/logo.svg", {
  query: "?url",
  import: "default",
  eager: true,
});
const brandFiles = import.meta.glob<{ brandName: string }>(
  "../../../../../services/datarecipient/brands/*/brand.json",
  { import: "default", eager: true },
);
const photoFiles = import.meta.glob<string>(
  "../../../../../services/datarecipient/brands/*/*.webp",
  { query: "?url", import: "default", eager: true },
);

const presetDir = (name: string) => `../../../../../services/datarecipient/brands/${name}`;

function required<T>(value: T | undefined, what: string): T {
  if (value === undefined) throw new Error(`the preset has no ${what}`);
  return value;
}

const photoNames = ["hero.webp", "access.webp"] as const satisfies Brand["photos"];

export const presets = Object.entries(brandStyles).map(([path, styles]) => {
  const name =
    path
      .split("/")
      .at(-1)
      ?.replace(/\.css$/, "") ?? path;
  const photos = Object.fromEntries(
    photoNames.flatMap((file) => {
      const url = photoFiles[`${presetDir(name)}/${file}`];
      return url ? [[file, url]] : [];
    }),
  );
  return {
    name,
    styles,
    logo: required(logos[`${presetDir(name)}/logo.svg`], `${name}/logo.svg`),
    brandName: required(brandFiles[`${presetDir(name)}/brand.json`], `${name}/brand.json`)
      .brandName,
    photos,
  };
});

export type Preset = (typeof presets)[number];

function loaded(image: HTMLImageElement): Promise<unknown> {
  return new Promise((resolve, reject) => {
    image.addEventListener("load", resolve, { once: true });
    image.addEventListener("error", reject, { once: true });
  });
}

// The test server has no /brand/logo.svg, so the first load of the logo fails. Firefox can send that error event after
// the change of the source, so the change starts again after an error.
function showLogo(image: HTMLImageElement, url: string, attempts = 3): Promise<unknown> {
  const done = loaded(image);
  image.src = url;
  return done.catch((error: unknown) => {
    if (attempts <= 1) throw error;
    return showLogo(image, url, attempts - 1);
  });
}

// showPreset serves the brand and the photos of the preset, and loads its stylesheet. The logo of the page has the URL
// of the data recipient, so the test changes it to the URL of the test server. (The browser keeps an image for its
// URL, so one URL cannot give the logo of each preset.)
export async function showPreset(preset: Preset, url: string) {
  serveBrand({
    brandName: preset.brandName,
    photos: photoNames.filter((file) => file in preset.photos),
    contactEmail: "cdr@example.test",
  });
  worker.use(
    // The data recipient serves the photos at /brand/<file name>, and the test server has them at a different URL.
    http.untyped.get("/brand/:file", ({ params }) => {
      const photo = preset.photos[String(params.file)];
      return photo ? fetch(photo) : undefined;
    }),
  );
  await new Promise((resolve, reject) => {
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = preset.styles;
    link.dataset.brand = "";
    link.addEventListener("load", resolve);
    link.addEventListener("error", reject);
    document.head.append(link);
  });
  renderApp(url);
  await expect
    .poll(() => document.querySelector("footer")?.textContent ?? "")
    .toContain(preset.brandName);
  const images = [...document.querySelectorAll<HTMLImageElement>('img[src="/brand/logo.svg"]')];
  await Promise.all(images.map((logo) => showLogo(logo, preset.logo)));
  await document.fonts.ready;
}
