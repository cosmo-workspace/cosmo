/**
 * vitest globalSetup: runs before the test workers start.
 */
export default function setup() {
  // Expected values and snapshots are written in JST, so fix the time zone
  // to make the tests independent of the environment (e.g. UTC on CI).
  process.env.TZ = "Asia/Tokyo";
}
