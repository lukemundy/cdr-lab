import { useLocation, useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

function tokenOf(hash: string): string {
  return new URLSearchParams(hash).get("token") ?? "";
}

// useLinkToken reads the token from the fragment of an email link, which the browser does not send to the server. A
// second link in the same tab changes only the fragment, so the page takes the token of each new fragment.
export function useLinkToken(path: "/verify-email" | "/new-password") {
  const hash = useLocation({ select: (location) => location.hash });
  const [link, setLink] = useState(() => ({ token: tokenOf(hash), broken: tokenOf(hash) === "" }));
  const navigate = useNavigate();

  if (hash !== "" && tokenOf(hash) !== link.token) {
    setLink({ token: tokenOf(hash), broken: tokenOf(hash) === "" });
  }

  // The address bar and the history then have no token.
  useEffect(() => {
    if (hash !== "") void navigate({ to: path, hash: "", replace: true });
  }, [hash, navigate, path]);

  return {
    token: link.token,
    broken: link.broken,
    setBroken: () => setLink((current) => ({ ...current, broken: true })),
  };
}
