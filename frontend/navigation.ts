import { createContext, useCallback, useEffect, useRef, useState } from "react";
import type { Page } from "./types";

export const Navigation = createContext<(href: string) => void>(() => {});
const headers = { Accept: "application/json" };

export function useNavigation(initial: Page) {
  const [page, setPage] = useState(initial);
  const [revision, setRevision] = useState(0);
  const [pending, setPending] = useState(false);
  const current = useRef<AbortController | null>(null);
  const submitting = useRef(false);

  const setCount = useCallback((Count: number) => {
    setPage((previous) => ({ ...previous, Count }));
  }, []);

  const navigate = useCallback(
    async (
      href: string,
      mode: "push" | "pop" | "replace" = "push",
      body?: URLSearchParams,
    ) => {
      if (submitting.current && mode !== "pop") return;
      current.current?.abort();
      const controller = new AbortController();
      current.current = controller;
      const { signal } = controller;
      submitting.current = !!body;
      setPending(true);
      const url = new URL(href, location.href);
      const samePath = url.pathname === location.pathname;
      let next: Page;
      try {
        if (body && url.pathname.startsWith("/compare/")) {
          const removal = await fetch(url.href, {
            method: "POST",
            headers,
            signal,
          });
          if (!removal.ok) throw new Error("Comparison removal failed");
          url.pathname = "/compare";
          body = undefined;
        }
        const response = await fetch(url.href, {
          method: body ? "POST" : "GET",
          headers: body
            ? {
                ...headers,
                "Content-Type": "application/x-www-form-urlencoded",
              }
            : headers,
          body: body?.toString(),
          signal,
        });
        // Validation errors and error pages also carry renderable page data.
        if (
          response.status === 404 &&
          !response.headers.get("content-type")?.includes("application/json")
        ) {
          next = { Page: "missing", Count: 0, Data: null };
        } else {
          next = await response.json();
          if (!next.Page) throw new Error("Missing page data");
        }
      } catch {
        if (signal.aborted) return;
        next = { Page: "error", Count: 0, Data: null };
      }
      if (signal.aborted) return;
      if (mode === "replace") history.replaceState(null, "", url);
      if (mode === "push" && location.href !== url.href)
        history.pushState(null, "", url);
      setPage(next);
      // Reset uncontrolled inputs when returning to a different filter or period.
      setRevision((value) => value + 1);
      setPending(false);
      submitting.current = false;
      if (!samePath || mode === "pop") window.scrollTo(0, 0);
    },
    [],
  );

  useEffect(() => {
    function click(event: MouseEvent) {
      if (
        event.defaultPrevented ||
        event.button !== 0 ||
        event.metaKey ||
        event.ctrlKey ||
        event.shiftKey ||
        event.altKey
      )
        return;
      const link =
        event.target instanceof Element &&
        event.target.closest<HTMLAnchorElement>("a[href]");
      if (
        !link ||
        link.origin !== location.origin ||
        link.target ||
        link.hasAttribute("download") ||
        link.hash
      )
        return;
      event.preventDefault();
      navigate(link.href);
    }
    function submit(event: SubmitEvent) {
      const form = event.target;
      if (
        event.defaultPrevented ||
        !(form instanceof HTMLFormElement) ||
        form.target
      )
        return;
      const url = new URL(form.action);
      if (url.origin !== location.origin) return;
      event.preventDefault();
      const fields = new URLSearchParams();
      new FormData(form).forEach((value, key) =>
        fields.append(key, String(value)),
      );
      if (form.method === "get") {
        url.search = fields.toString();
        navigate(url.href);
      } else {
        if (fields.has("days"))
          url.searchParams.set("days", fields.get("days")!);
        navigate(url.href, "replace", fields);
      }
    }
    const pop = () => navigate(location.href, "pop");
    document.addEventListener("click", click);
    document.addEventListener("submit", submit);
    window.addEventListener("popstate", pop);
    return () => {
      current.current?.abort();
      document.removeEventListener("click", click);
      document.removeEventListener("submit", submit);
      window.removeEventListener("popstate", pop);
    };
  }, [navigate]);

  return { page, pending, revision, navigate, setCount };
}
