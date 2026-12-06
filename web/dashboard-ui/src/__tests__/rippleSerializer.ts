import type { SnapshotSerializer } from "vitest";

/** the ripples of MUI (TouchRipple), which a click on a button adds for a while */
const ripple = ".MuiTouchRipple-ripple";

/** the nodes without ripples, which the serializer prints as they are */
const cleaned = new WeakSet<Node>();

/**
 * A snapshot serializer that removes the ripples of MUI from a snapshot. A click adds a ripple, and
 * a timer of MUI (550 ms) removes it, so without it a snapshot after a click would depend on the
 * time the test took.
 */
export const rippleSerializer: SnapshotSerializer = {
  test: (val) =>
    (val instanceof Element || val instanceof DocumentFragment) &&
    !cleaned.has(val) &&
    val.querySelector(ripple) !== null,
  serialize: (val, config, indentation, depth, refs, printer) => {
    const clone = val.cloneNode(true) as Element | DocumentFragment;
    for (const e of clone.querySelectorAll(ripple)) e.remove();
    cleaned.add(clone);
    return printer(clone, config, indentation, depth, refs);
  },
};
