import queryString, { ParseOptions, StringifyOptions } from "query-string";
import React, {
  useCallback,
  useLayoutEffect,
  useMemo,
  useReducer,
  useRef,
} from "react";
import { useLocation, useNavigate } from "react-router";

// Keep the state in the query string of the URL.
// It works like @ahooksjs/use-url-state 3.5.1, which is no longer maintained.

export interface UrlStateOptions {
  navigateMode?: "push" | "replace";
  parseOptions?: ParseOptions;
  stringifyOptions?: StringifyOptions;
}

type UrlState = Record<string, any>;

const baseParseOptions: ParseOptions = {
  parseNumbers: false,
  parseBooleans: false,
};

const baseStringifyOptions: StringifyOptions = {
  skipNull: false,
  skipEmptyString: false,
};

export const useUrlState = <S extends UrlState = UrlState>(
  initialState?: S | (() => S),
  options?: UrlStateOptions
) => {
  type State = Partial<{ [key in keyof S]: any }>;
  const {
    navigateMode = "push",
    parseOptions,
    stringifyOptions,
  } = options || {};
  const location = useLocation();
  const navigate = useNavigate();
  const [, update] = useReducer((n: number) => n + 1, 0);

  const initialStateRef = useRef(
    typeof initialState === "function" ? initialState() : initialState || {}
  );

  const queryFromUrl = useMemo(
    () =>
      queryString.parse(location.search, {
        ...baseParseOptions,
        ...parseOptions,
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [location.search]
  );

  const targetQuery: State = useMemo(
    () => ({ ...initialStateRef.current, ...queryFromUrl }),
    [queryFromUrl]
  );

  // The query that the setState of this hook last navigated to, which a render shows only later: the router
  // applies a new location in a transition, after a render with the old one. A setState before that (e.g. the search
  // typed right after a filter is set) builds on it, not on the query of the last render, so that it does not drop
  // the change of the previous setState. It follows the URL when a render of a new URL is committed (e.g. after the
  // back button), not in the render, which may not be committed.
  const latestQueryRef = useRef(queryFromUrl);
  const committedSearchRef = useRef(location.search);
  useLayoutEffect(() => {
    if (committedSearchRef.current !== location.search) {
      committedSearchRef.current = location.search;
      latestQueryRef.current = queryFromUrl;
    }
  }, [location.search, queryFromUrl]);

  const setState = (s: React.SetStateAction<State>) => {
    const latestQuery = latestQueryRef.current;
    const newQuery =
      typeof s === "function"
        ? s({ ...initialStateRef.current, ...latestQuery })
        : s;
    latestQueryRef.current = { ...latestQuery, ...newQuery };
    // Re-render even when the query string does not change.
    update();
    navigate(
      {
        hash: location.hash,
        search:
          queryString.stringify(latestQueryRef.current, {
            ...baseStringifyOptions,
            ...stringifyOptions,
          }) || "?",
      },
      { replace: navigateMode === "replace", state: location.state }
    );
  };

  // Return a setter that keeps its identity, as the original does.
  const setStateRef = useRef(setState);
  setStateRef.current = setState;
  const stableSetState = useCallback(
    (s: React.SetStateAction<State>) => setStateRef.current(s),
    []
  );

  return [targetQuery, stableSetState] as const;
};
