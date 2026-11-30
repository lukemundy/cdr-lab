// The page of a bank is on a different origin, so the router cannot open it. A test replaces open, because a test
// page that navigates away stops the test. A test replaces print, because the print dialog stops the test.
export const browser = {
  open: (url: string) => window.location.assign(url),
  print: () => window.print(),
};
