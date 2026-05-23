/* eslint-disable @typescript-eslint/no-require-imports */

type ApiMode = 'http' | 'mock';

function importPaymentService(apiMode: ApiMode = 'mock'): typeof import('@/services/payment') {
  jest.resetModules();
  jest.doMock('@/config/env', () => ({
    config: {
      EXPO_PUBLIC_API_MODE: apiMode,
      EXPO_PUBLIC_API_URL: undefined,
    },
  }));
  jest.doMock('@/services/firebase/utils', () => ({
    reportError: jest.fn(),
  }));
  jest.doMock('@/store/store', () => ({
    store: {
      dispatch: jest.fn(),
    },
  }));

  return require('@/services/payment') as typeof import('@/services/payment');
}

describe('payment service facade', () => {
  afterEach(() => {
    jest.useRealTimers();
    jest.resetModules();
    jest.clearAllMocks();
  });

  it('delegates payment actions to the configured repository', async () => {
    jest.useFakeTimers();
    const service = importPaymentService();

    const createPromise = service.createPaymentIntent({
      amountCents: 1200,
      currency: 'EUR',
      parkingId: 'parking-1',
    });
    await jest.runAllTimersAsync();

    await expect(createPromise).resolves.toMatchObject({
      clientSecret: expect.stringContaining('_secret_mock'),
      customerId: 'cus_mock_123',
    });

    const paymentPromise = service.getPayment({ paymentId: 'payment-1' });
    await jest.runAllTimersAsync();

    await expect(paymentPromise).resolves.toMatchObject({
      paymentId: 'payment-1',
      status: 'paid',
    });
  });

  it('creates an HTTP repository when API mode is http', () => {
    const service = importPaymentService('http');
    const { HttpPaymentRepository } =
      require('@/services/payment/payment-repository') as typeof import('@/services/payment/payment-repository');

    expect(service.getPaymentRepository()).toBeInstanceOf(HttpPaymentRepository);
  });
});
