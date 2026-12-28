import { Fragment } from "react";
import { visible } from "./visible";

/** Text that wraps only at the given places, so names are not cut mid-word. */
export function Breakable({ text, at = /(?<=\/)|(?=\.scenario)/ }: { text: string; at?: RegExp }) {
  let offset = 0;
  return visible(text)
    .split(at)
    .map((part) => {
      offset += part.length;
      return (
        <Fragment key={offset}>
          {part}
          <wbr />
        </Fragment>
      );
    });
}
