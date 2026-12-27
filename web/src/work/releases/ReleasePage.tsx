import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError } from "../../api/client";
import { Button } from "../../ui";

// HTML collapses runs of whitespace. Spell out ambiguous characters
// and their escape marker only in labels. Always send the original id.
export function identityLabel(id: string) {
  if (!/^\s|\s$|\s\s|[^\S ]|[\\\p{Cc}\p{Cf}]/u.test(id)) return id;
  return id.replace(/[\s\\\p{Cc}\p{Cf}]/gu, c => "\\u{" + c.codePointAt(0)!.toString(16) + "}");
}

type Slice<T> = { items: T[]; total: number; next_cursor: string | null };

// Keep just one visible page. Only the server can issue a boundary. The
// stack also lets a user return after the last page emptied on another device.
export function useReleasePage<T>(load: (cursor?: string) => Promise<Slice<T>>) {
  const [trail, setTrail] = useState<string[]>([]);
  const [page, setPage] = useState<Slice<T> | null>(null);
  const [error, setError] = useState("");
  const request = useRef(0);

  const move = useCallback((next: string[]) => {
    request.current++;
    setPage(null);
    setError("");
    setTrail(next);
  }, []);
  const reset = useCallback(() => move([]), [move]);

  useEffect(() => {
    const current = ++request.current;
    load(trail.at(-1)).then(value => {
      if (current === request.current) setPage(value);
    }).catch(err => {
      if (current === request.current) setError(err instanceof ApiError ? err.message : "Request failed.");
    });
    return () => { request.current++; };
  }, [load, trail]);

  const cursor = page?.next_cursor;
  const next = cursor && !trail.includes(cursor) ? () => move([...trail, cursor]) : undefined;
  const previous = trail.length ? () => move(trail.slice(0, -1)) : undefined;
  return { page, error, reset, retry: () => move([...trail]), previous, next, number: trail.length + 1 };
}

export function ReleasePages({ name, pages, disabled }: {
  name: "imports" | "releases";
  pages: Pick<ReturnType<typeof useReleasePage>, "number" | "previous" | "next">;
  disabled: boolean;
}) {
  if (!pages.previous && !pages.next) return null;
  return <nav className="library-toolbar" aria-label={name + " pages"}>
    <Button disabled={disabled || !pages.previous} onClick={pages.previous}>Previous {name}</Button>
    <span role="status">Page {pages.number}</span>
    <Button disabled={disabled || !pages.next} onClick={pages.next}>Next {name}</Button>
  </nav>;
}
