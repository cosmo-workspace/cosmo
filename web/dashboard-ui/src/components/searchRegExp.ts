/**
 * toSearchRegExp: a case-insensitive regular expression that matches the search text as it is.
 * The characters of regular expressions, such as "(" and ".", are escaped.
 */
export const toSearchRegExp = (search: string) =>
  new RegExp(search.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "i");
