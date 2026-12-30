declare module "foliate-js/paginator.js" {
  // Only the surface inspected at the commit pinned in ADR-0031.
  export class Paginator extends HTMLElement {
    open(book: {
      dir: "ltr" | "rtl";
      sections: { id: string; load(): string; unload(): void }[];
    }): void;
    goTo(target: { index: number; anchor: (doc: Document) => Range }): Promise<void>;
    getContents(): { index: number; doc: Document }[];
    destroy(): void;
  }
}
