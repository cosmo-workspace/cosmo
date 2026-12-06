// jest-dom adds custom jest matchers for asserting on DOM nodes.
// allows you to do things like:
// expect(element).toHaveTextContent(/react/i)
// learn more: https://github.com/testing-library/jest-dom
import { createSerializer } from "@emotion/jest";
import { cleanup } from "@testing-library/react";
import "@testing-library/jest-dom";
import { afterEach, expect } from "vitest";
import { reactIdSerializer } from "./__tests__/reactIdSerializer";
import { rippleSerializer } from "./__tests__/rippleSerializer";

// https://github.com/mui-org/material-ui/issues/21701
// expect.addSnapshotSerializer({
// 	test: function (val) {
// 		return val && typeof val === "string" && val.indexOf("mui-") >= 0;
// 	},
// 	print: function (val) {
// 		let str = val as string;
// 		str = str.replace(/mui-[0-9]*/g, "mui-0000_for_toMatchSnapShot");
// 		return `"${str}"`;
// 	}
// });

expect.addSnapshotSerializer(createSerializer());
// added after the serializer of emotion, so that it is tried before it
expect.addSnapshotSerializer(reactIdSerializer);
// added last, so that it is tried first: the other serializers print the node without the ripples
expect.addSnapshotSerializer(rippleSerializer);

//globalThis.IS_REACT_ACT_ENVIRONMENT = true;

afterEach(() => {
  // unmount first: a dialog leaves the attribute style on the body when it closes
  cleanup();
  // the next test starts with the body without attributes, which the snapshots of the body show
  for (const name of document.body.getAttributeNames()) {
    document.body.removeAttribute(name);
  }
});
