import { create } from "@bufbuild/protobuf";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import {
  Event,
  EventSchema,
} from "../../../proto/gen/dashboard/v1alpha1/event_pb";
import { EventDetailDialog } from "../../../views/organisms/EventDetailDialog";
import { check, step } from "../../testcase";

const first = new Date(2024, 0, 2, 3, 4, 5);
const last = new Date(2024, 0, 3, 6, 7, 8);
/** the time the server sends for an event with no time (the zero time of Go) */
const zeroTime = timestampFromDate(new Date("0001-01-01T00:00:00Z"));

/** the events of EVT-09 */
const events = {
  event1: create(EventSchema, {
    id: "event1",
    eventTime: timestampFromDate(first),
    series: { count: 2, lastObservedTime: timestampFromDate(last) },
  }),
  event2: create(EventSchema, {
    id: "event2",
    eventTime: zeroTime,
    series: { count: 1, lastObservedTime: zeroTime },
  }),
  event3: create(EventSchema, { id: "event3" }),
};

/** FirstTimestamp and LastTimestamp in the dialog of the event */
const times = (event: Event) => {
  render(<EventDetailDialog event={event} onClose={() => {}} />);
  const shown = [
    (screen.getByLabelText("FirstTimestamp") as HTMLInputElement).value,
    (screen.getByLabelText("LastTimestamp") as HTMLInputElement).value,
  ];
  cleanup();
  return shown;
};

describe("EventDetailDialog", () => {
  afterEach(() => {
    cleanup();
  });

  it("EVT-09 Times in the event detail dialog of events with no time", async () => {
    await step("1", async () => {
      await check.ui(() =>
        expect({
          event1: times(events.event1),
          event2: times(events.event2),
          event3: times(events.event3),
        }).toEqual({
          event1: [first.toLocaleString(), last.toLocaleString()],
          event2: ["-", "-"],
          event3: ["-", "-"],
        })
      );
    });
  });
});
