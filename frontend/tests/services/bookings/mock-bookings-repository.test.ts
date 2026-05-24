import { MockBookingRepository } from '@/services/bookings/mock-bookings-repository';

describe('MockBookingRepository', () => {
  let repository: MockBookingRepository;

  beforeEach(() => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date('2026-05-03T11:00:00.000Z'));
    repository = new MockBookingRepository();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  async function resolveWithTimers<T>(promise: Promise<T>): Promise<T> {
    let isSettled = false;
    void promise.then(
      () => {
        isSettled = true;
      },
      () => {
        isSettled = true;
      },
    );

    for (let index = 0; index < 10 && !isSettled; index += 1) {
      await jest.runOnlyPendingTimersAsync();
      await Promise.resolve();
    }

    return promise;
  }

  it('returns booking details for active, upcoming, and past mock bookings', async () => {
    await expect(
      resolveWithTimers(repository.getBookingDetails('active-1')),
    ).resolves.toMatchObject({
      id: 'active-1',
      status: 'active',
      hostIsOnline: true,
    });

    await expect(
      resolveWithTimers(repository.getBookingDetails('upcoming-2')),
    ).resolves.toMatchObject({
      id: 'upcoming-2',
      status: 'pending',
      entryCode: '',
    });

    await expect(
      resolveWithTimers(repository.getBookingDetails('upcoming-1')),
    ).resolves.toMatchObject({
      id: 'upcoming-1',
      status: 'active',
    });

    await expect(resolveWithTimers(repository.getBookingDetails('past-2'))).resolves.toMatchObject({
      id: 'past-2',
      status: 'cancelled',
      hostIsOnline: false,
    });

    await expect(resolveWithTimers(repository.getBookingDetails('past-3'))).resolves.toMatchObject({
      id: 'past-3',
      hasUserReview: true,
      status: 'completed',
    });

    await expect(resolveWithTimers(repository.getBookingDetails('past-5'))).resolves.toMatchObject({
      id: 'past-5',
      status: 'rejected',
    });
  });

  it('throws when mock booking details are unavailable', async () => {
    const promise = repository.getBookingDetails('missing');
    await expect(resolveWithTimers(promise)).rejects.toThrow('Booking details are unavailable');
  });

  it('returns owner mock bookings and resolves no-op owner actions', async () => {
    await expect(resolveWithTimers(repository.getOwnerBookings())).resolves.toEqual(
      expect.arrayContaining([
        expect.objectContaining({ id: 'owner-booking-1', status: 'pending' }),
        expect.objectContaining({ id: 'owner-booking-3', status: 'confirmed' }),
        expect.objectContaining({ id: 'owner-booking-4', status: 'completed' }),
        expect.objectContaining({ id: 'owner-booking-5', status: 'canceled' }),
      ]),
    );

    await expect(resolveWithTimers(repository.confirmBooking('owner-booking-1'))).resolves.toBe(
      undefined,
    );
    await expect(resolveWithTimers(repository.rejectBooking('owner-booking-1'))).resolves.toBe(
      undefined,
    );
  });
});
