import { useEffect, useState } from "react";

function currentHash() {
  return window.location.hash || "#/dashboard";
}

export function useHashRoute() {
  const [hash, setHash] = useState(currentHash);

  useEffect(() => {
    const listener = () => setHash(currentHash());
    window.addEventListener("hashchange", listener);
    return () => window.removeEventListener("hashchange", listener);
  }, []);

  const navigate = (next: string) => {
    window.location.hash = next;
    setHash(next);
  };

  return { hash, navigate };
}
