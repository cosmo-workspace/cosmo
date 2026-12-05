import { create } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import {
  Event,
  EventSchema,
} from "../../../proto/gen/dashboard/v1alpha1/event_pb";
import {
  EventsDataGrid,
  formatTimeSince,
} from "../../../views/atoms/EventsDataGrid";
import { EventDetailDialogContext } from "../../../views/organisms/EventDetailDialog";
import { latestTime } from "../../../views/organisms/EventModule";
import { check, step } from "../../testcase";

const clock = new Date(2024, 0, 3, 0, 0, 0);
const before = (milisec: number) =>
  timestampFromDate(new Date(clock.getTime() - milisec));
const after = (milisec: number) => before(-milisec);
const minutes = 60 * 1000;
const hours = 60 * minutes;
/** the time the server sends for an event with no time (the zero time of Go) */
const zeroTime = timestampFromDate(new Date("0001-01-01T00:00:00Z"));

/** the events of EVT-07 */
const events = [
  create(EventSchema, { id: "event1", eventTime: before(30 * minutes) }),
  create(EventSchema, { id: "event2", eventTime: before(25 * hours) }),
  create(EventSchema, { id: "event3", eventTime: before(48 * hours) }),
  create(EventSchema, {
    id: "event4",
    eventTime: zeroTime,
    series: { count: 1, lastObservedTime: zeroTime },
  }),
  create(EventSchema, { id: "event5" }),
  create(EventSchema, {
    id: "event6",
    eventTime: before(3 * hours),
    series: { count: 1, lastObservedTime: zeroTime },
  }),
];

const renderGrid = (events: Event[]) =>
  render(
    <EventDetailDialogContext.Provider>
      <EventsDataGrid
        events={events}
        clock={clock}
        // render all the rows and columns, whatever the size of jsdom
        dataGridProps={{ disableVirtualization: true }}
      />
    </EventDetailDialogContext.Provider>
  );

/** the text of the LastSeen of each row */
const lastSeen = () =>
  Object.fromEntries(
    screen
      .getAllByRole("row")
      .filter((row) => row.dataset.id)
      .map((row) => [
        row.dataset.id,
        row.querySelector('[data-field="eventTime"]')?.textContent,
      ])
  );

const expected = {
  event1: "30m0s",
  event2: "1d1h",
  event3: "2d0h",
  event4: "-",
  event5: "-",
  event6: "3h0m0s",
};

describe("EventsDataGrid", () => {
  afterEach(() => {
    cleanup();
  });

  it("EVT-07 LastSeen of old events and events with no time", async () => {
    await step("1", async () => {
      renderGrid(events);
      await check.ui(() => expect(lastSeen()).toEqual(expected));
    });
  });

  it("the time of the events in the menu of the bell is the same as LastSeen", () => {
    // the menu of the bell in the header (PageTemplate) shows this
    const shown = Object.fromEntries(
      events.map((e) => [e.id, formatTimeSince(clock, latestTime(e))])
    );
    expect(shown).toEqual(expected);
  });

  it("EVT-08 LastSeen of events after the clock of the browser", async () => {
    await step("1", async () => {
      renderGrid([
        create(EventSchema, { id: "event1", eventTime: after(500) }),
        create(EventSchema, { id: "event2", eventTime: after(90 * 1000) }),
        create(EventSchema, { id: "event3", eventTime: after(2 * hours) }),
      ]);
      await check.ui(() =>
        expect(lastSeen()).toEqual({
          event1: "0s",
          event2: "0s",
          event3: "0s",
        })
      );
    });
  });
});
