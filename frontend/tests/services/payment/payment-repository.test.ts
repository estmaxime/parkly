import { _resetPaymentRepository, getPaymentRepository } from '@/services/payment';
import { MockPaymentRepository } from '@/services/payment/mock-payment-repository';
import { HttpPaymentRepository } from '@/services/payment/payment-repository';
import { paymentApi } from '@/store/api/payment-api';

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_MODE: 'mock',
    EXPO_PUBLIC_API_URL: undefined,
  },
}));

jest.mock('@/services/firebase/utils', () => ({
  reportError: jest.fn(),
}));

describe('getPaymentRepository mode selection', () => {
  beforeEach(() => {
    _resetPaymentRepository();
  });

  it('returns MockPaymentRepository when API mode is mock', () => {
    expect(getPaymentRepository()).toBeInstanceOf(MockPaymentRepository);
  });

  it('reuses the same payment repository instance until reset', () => {
    const first = getPaymentRepository();
    const second = getPaymentRepository();

    expect(second).toBe(first);

    _resetPaymentRepository();

    expect(getPaymentRepository()).not.toBe(first);
  });
});

describe('MockPaymentRepository', () => {
  let repository: MockPaymentRepository;

  beforeEach(() => {
    repository = new MockPaymentRepository();
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('creates a paid mock payment intent for positive amounts', async () => {
    const startedAt = new Date('2026-05-13T10:00:00Z').getTime();
    jest.setSystemTime(startedAt);

    const createPromise = repository.createPaymentIntent({
      amountCents: 1200,
      currency: 'EUR',
      parkingId: 'parking-1',
    });

    await jest.runAllTimersAsync();

    const resolvedAt = startedAt + 700;
    await expect(createPromise).resolves.toEqual({
      paymentId: `mock-payment-${resolvedAt}`,
      intentId: `pi_mock_${resolvedAt}`,
      clientSecret: `pi_mock_${resolvedAt}_secret_mock`,
      ephemeralKey: `ek_mock_${resolvedAt}`,
      customerId: 'cus_mock_123',
    });
  });

  it('rejects non-positive mock payment amounts', async () => {
    const createPromise = repository.createPaymentIntent({
      amountCents: 0,
      currency: 'EUR',
      parkingId: 'parking-1',
    });

    const expectation = expect(createPromise).rejects.toThrow('Payment amount must be positive');

    await jest.runAllTimersAsync();
    await expectation;
  });

  it('returns the requested mock payment id from getPayment', async () => {
    const paymentPromise = repository.getPayment({ paymentId: 'payment-override' });

    await jest.runAllTimersAsync();

    await expect(paymentPromise).resolves.toMatchObject({
      paymentId: 'payment-override',
      status: 'paid',
      currency: 'EUR',
    });
  });
});

describe('HttpPaymentRepository', () => {
  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('dispatches createPaymentIntent through the payment API endpoint', async () => {
    const input = {
      amountCents: 1500,
      currency: 'EUR',
      parkingId: 'parking-1',
    };
    const response = {
      paymentId: 'payment-1',
      intentId: 'pi_123',
      clientSecret: 'pi_123_secret_abc',
      ephemeralKey: 'ek_123',
      customerId: 'cus_123',
    };
    const action = jest.fn() as unknown as ReturnType<
      typeof paymentApi.endpoints.createPaymentIntent.initiate
    >;
    const initiateSpy = jest
      .spyOn(paymentApi.endpoints.createPaymentIntent, 'initiate')
      .mockReturnValue(action);
    const dispatch = jest.fn().mockResolvedValue({ data: response });
    const repository = new HttpPaymentRepository(dispatch as never);

    await expect(repository.createPaymentIntent(input)).resolves.toEqual(response);

    expect(initiateSpy).toHaveBeenCalledWith(input);
    expect(dispatch).toHaveBeenCalledWith(action);
  });

  it('dispatches getPayment as an uncached one-shot query', async () => {
    const response = {
      paymentId: 'payment-1',
      stripePaymentId: 'pi_123',
      userId: 'user-1',
      parkingId: 'parking-1',
      amountCents: 1500,
      currency: 'EUR',
      status: 'paid' as const,
      createdAt: '2026-05-13T10:00:00Z',
    };
    const action = jest.fn() as unknown as ReturnType<
      typeof paymentApi.endpoints.getPayment.initiate
    >;
    const initiateSpy = jest
      .spyOn(paymentApi.endpoints.getPayment, 'initiate')
      .mockReturnValue(action);
    const dispatch = jest.fn().mockResolvedValue({ data: response });
    const repository = new HttpPaymentRepository(dispatch as never);

    await expect(repository.getPayment({ paymentId: 'payment-1' })).resolves.toEqual(response);

    expect(initiateSpy).toHaveBeenCalledWith(
      { paymentId: 'payment-1' },
      {
        subscribe: false,
        forceRefetch: true,
      },
    );
    expect(dispatch).toHaveBeenCalledWith(action);
  });

  it('throws backend messages from payment API failures', async () => {
    const dispatch = jest.fn().mockResolvedValue({
      error: { status: 400, data: { message: 'Payment amount must be positive' } },
    });
    const repository = new HttpPaymentRepository(dispatch as never);

    await expect(
      repository.createPaymentIntent({ amountCents: 0, currency: 'EUR' }),
    ).rejects.toThrow('Payment amount must be positive');
  });
});
