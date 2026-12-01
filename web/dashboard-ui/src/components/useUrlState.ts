import queryString, { ParseOptions, StringifyOptions } from "query-string";
import React, { useCallback, useMemo, useReducer, useRef } from "react";
import { useLocation, useNavigate } from "react-router-dom";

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

  const setState = (s: React.SetStateAction<State>) => {
    const newQuery = typeof s === "function" ? s(targetQuery) : s;
    // Re-render even when the query string does not change.
    update();
    navigate(
      {
        hash: location.hash,
        search:
          queryString.stringify(
            { ...queryFromUrl, ...newQuery },
            { ...baseStringifyOptions, ...stringifyOptions }
          ) || "?",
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
