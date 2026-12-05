import { act, cleanup, renderHook } from "@testing-library/react";
import React from "react";
import { flushSync } from "react-dom";
import { MemoryRouter, useLocation, useNavigate } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { useUrlState } from "../../components/useUrlState";

afterEach(cleanup);

const render = (initialEntry = "/user") =>
  renderHook(
    () => {
      const [state, setState] = useUrlState(
        { search: "", filterRoles: [] },
        {
          parseOptions: { arrayFormat: "comma" },
          stringifyOptions: { arrayFormat: "comma", skipEmptyString: true },
        }
      );
      const location = useLocation();
      const navigate = useNavigate();
      return { state, setState, location, navigate };
    },
    {
      wrapper: ({ children }: { children: React.ReactNode }) => (
        <MemoryRouter initialEntries={[initialEntry]}>{children}</MemoryRouter>
      ),
    }
  );

describe("useUrlState", () => {
  it("keeps the state of the URL", () => {
    const { result } = render("/user?search=tom&filterRoles=a,b");
    expect(result.current.state).toEqual({
      search: "tom",
      filterRoles: ["a", "b"],
    });
  });

  it("sets the state in the URL", () => {
    const { result } = render();
    act(() => result.current.setState({ search: "tom" }));
    expect(result.current.location.search).toBe("?search=tom");
    expect(result.current.state).toEqual({ search: "tom", filterRoles: [] });
  });

  it("keeps both changes of two updates before a render", () => {
    const { result } = render();
    act(() => {
      // e.g. the role filter set after the users are loaded, and the search typed right after it. The router
      // applies the new location in a transition, so React renders the old one in between.
      flushSync(() => result.current.setState({ filterRoles: ["a", "b"] }));
      result.current.setState({ search: "tom" });
    });
    expect(result.current.location.search).toBe("?filterRoles=a,b&search=tom");
    expect(result.current.state).toEqual({
      search: "tom",
      filterRoles: ["a", "b"],
    });
  });

  it("gives the state after the previous update to a function before a render", () => {
    const { result } = render("/user?filterRoles=a");
    act(() => {
      flushSync(() => result.current.setState({ search: "tom" }));
      result.current.setState((prev) => ({
        filterRoles: [...prev.filterRoles, "b"],
        search: prev.search + "2",
      }));
    });
    expect(result.current.state).toEqual({
      search: "tom2",
      filterRoles: ["a", "b"],
    });
  });

  it("follows a change of the URL made outside of it", () => {
    const { result } = render("/user?search=tom");
    act(() => result.current.setState({ filterRoles: ["a"] }));
    expect(result.current.location.search).toBe("?filterRoles=a&search=tom");
    // e.g. the back button or a link
    act(() => {
      result.current.navigate("/user?search=bob");
    });
    expect(result.current.state).toEqual({ search: "bob", filterRoles: [] });
    act(() => result.current.setState({ filterRoles: ["b"] }));
    expect(result.current.location.search).toBe("?filterRoles=b&search=bob");
  });
});
