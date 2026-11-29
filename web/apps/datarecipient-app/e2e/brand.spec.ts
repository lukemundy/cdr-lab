import { test } from "@playwright/test";

import { expectBrandLook } from "./brand";

test("the web app uses the page colour, the font and the mark of the brand", async ({ page }) => {
  await expectBrandLook(page, "/");
});
