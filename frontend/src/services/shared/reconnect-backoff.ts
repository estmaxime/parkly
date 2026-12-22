/** The longest first wait. It doubles with every failed attempt, up to the maximum. */
const FIRST_DELAY_MS = 2_000;
/** Kept short, because calls and chat messages don't arrive in real time during the wait. */
const MAX_DELAY_MS = 15_000;
/** A connection that lasted this long counts as working, so the next wait is a first one again. */
const STABLE_CONNECTION_MS = 10_000;

/**
 * Says how long to wait before a socket connects again. The waits get longer while the server stays
 * away, and they are random, so that the apps a restart disconnected don't all come back at once.
 */
export class ReconnectBackoff {
  private attempts = 0;
  private openedAt: number | null = null;

  /** Call it when the socket opens. */
  markOpen() {
    this.openedAt = Date.now();
  }

  /** Returns the wait before the next attempt, between half of the longest one and all of it. */
  nextDelay(): number {
    if (this.openedAt != null && Date.now() - this.openedAt >= STABLE_CONNECTION_MS) {
      this.attempts = 0;
    }
    this.openedAt = null;

    const longest = Math.min(MAX_DELAY_MS, FIRST_DELAY_MS * 2 ** this.attempts);
    this.attempts += 1;

    return (longest / 2) * (1 + Math.random());
  }

  /** Call it when the socket is closed on purpose. */
  reset() {
    this.attempts = 0;
    this.openedAt = null;
  }
}
