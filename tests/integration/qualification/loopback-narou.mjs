// Copied next to the pinned package by run-watch-qualification.sh.
// Install the transport before importing the actual CLI, including its parser,
// file writer and completion protocol. Never forward the original URL.
const base = process.env.QUALIFY_FAKE_BASE;
if (!/^http:\/\/127\.0\.0\.1:[1-9]\d{0,4}$/.test(base ?? "") || new URL(base).origin !== base) {
  throw Error("Expected the temporary loopback provider");
}
const localFetch = globalThis.fetch;
globalThis.fetch = (url, options) => {
  const episode = /^https:\/\/ncode\.syosetu\.com(\/n1234a\/[1-8]\/)$/.exec(url);
  if (!episode || (options?.method && options.method !== "GET")) throw Error("Unexpected fixture request");
  return localFetch(base + episode[1], { signal: options?.signal, redirect: "error" });
};
await import("./narou-text-downloader-fe03821/dist/index.js");
