import { describe, expect, it } from "vitest";
import { toSearchRegExp } from "../../components/searchRegExp";

describe("toSearchRegExp", () => {
  it("✅ matches the characters of regular expressions as they are", () => {
    for (const search of [
      "(",
      ")",
      "[",
      "]",
      "{",
      "}",
      ".",
      "*",
      "+",
      "?",
      "^",
      "$",
      "|",
      "\\",
    ]) {
      expect(`a${search}b`).toMatch(toSearchRegExp(search));
      expect("ab").not.toMatch(toSearchRegExp(search));
    }
  });

  it("✅ ignores the case", () => {
    expect("Back-off Pulling").toMatch(toSearchRegExp("pulling"));
    expect("alpha").toMatch(toSearchRegExp("ALP"));
  });

  it("✅ matches everything with the empty text", () => {
    expect("alpha").toMatch(toSearchRegExp(""));
  });
});
