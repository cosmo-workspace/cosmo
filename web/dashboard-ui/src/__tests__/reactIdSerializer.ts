import type { SnapshotSerializer } from "vitest";

/** the ids of React useId, e.g. "_r_0_", also in other ids, e.g. "_r_0_-label" */
const reactId = /_r_[0-9a-z]+_/g;

/** the nodes already numbered, which the serializer prints as they are */
const numbered = new WeakSet<Node>();

/** the node and the elements in it */
const elements = (node: Element | DocumentFragment): Element[] => [
  ...(node instanceof Element ? [node] : []),
  ...node.querySelectorAll("*"),
];

const hasReactId = (node: Element | DocumentFragment) =>
  elements(node).some((e) =>
    [...e.attributes].some((a) => a.value.match(reactId)),
  );

/**
 * A snapshot serializer that numbers the ids of React useId in a snapshot by their order in it.
 * React numbers them by the order of rendering in the test file, so without it the snapshot of
 * a test would depend on the tests that ran before it in the file.
 * Only the ids in attributes are numbered, not those in text or in string snapshots, and each element
 * of an array is numbered on its own.
 */
export const reactIdSerializer: SnapshotSerializer = {
  test: (val) =>
    (val instanceof Element || val instanceof DocumentFragment) &&
    !numbered.has(val) &&
    hasReactId(val),
  serialize: (val, config, indentation, depth, refs, printer) => {
    const clone = val.cloneNode(true) as Element | DocumentFragment;
    const ids = new Map<string, string>();
    const number = (id: string) => {
      if (!ids.has(id)) ids.set(id, `_r_${ids.size.toString(32)}_`);
      return ids.get(id)!;
    };
    numbered.add(clone);
    for (const e of elements(clone)) {
      numbered.add(e);
      for (const a of [...e.attributes]) {
        if (a.value.match(reactId)) a.value = a.value.replace(reactId, number);
      }
    }
    return printer(clone, config, indentation, depth, refs);
  },
};
