import { ReconnectBackoff } from '@/services/shared/reconnect-backoff';

describe('ReconnectBackoff', () => {
  let random: jest.SpyInstance<number, []>;

  beforeEach(() => {
    jest.useFakeTimers();
    random = jest.spyOn(Math, 'random').mockReturnValue(1);
  });

  afterEach(() => {
    random.mockRestore();
    jest.useRealTimers();
  });

  const nextDelays = (backoff: ReconnectBackoff, count: number) =>
    Array.from({ length: count }, () => backoff.nextDelay());

  it('doubles the longest wait up to 15 seconds', () => {
    expect(nextDelays(new ReconnectBackoff(), 5)).toEqual([2_000, 4_000, 8_000, 15_000, 15_000]);
  });

  it('spreads the waits between half of the longest one and all of it', () => {
    random.mockReturnValueOnce(0).mockReturnValueOnce(0.5);

    expect(nextDelays(new ReconnectBackoff(), 2)).toEqual([1_000, 3_000]);
  });

  it('starts over after a connection that lasted', () => {
    const backoff = new ReconnectBackoff();
    nextDelays(backoff, 3);

    backoff.markOpen();
    jest.advanceTimersByTime(10_000);

    expect(nextDelays(backoff, 2)).toEqual([2_000, 4_000]);
  });

  it('keeps waiting longer when the server drops each new connection', () => {
    const backoff = new ReconnectBackoff();
    nextDelays(backoff, 2);

    backoff.markOpen();
    jest.advanceTimersByTime(9_999);

    expect(backoff.nextDelay()).toBe(8_000);
  });

  it('starts over after a reset', () => {
    const backoff = new ReconnectBackoff();
    nextDelays(backoff, 3);
    backoff.reset();

    expect(backoff.nextDelay()).toBe(2_000);
  });
});
