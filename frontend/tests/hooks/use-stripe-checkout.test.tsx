import { act, renderHook } from '@testing-library/react-native';

import { config } from '@/config/env';
import { useStripeCheckout } from '@/hooks/use-stripe-checkout';

const mockCreatePaymentIntent = jest.fn();
const mockGetPayment = jest.fn();
const mockInitPaymentSheet = jest.fn();
const mockPresentPaymentSheet = jest.fn();
jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_MODE: 'mock',
    EXPO_PUBLIC_APP_ENV: 'test',
    EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY: undefined,
  },
}));

jest.mock('@/services/payment', () => ({
  createPaymentIntent: (...args: unknown[]) => mockCreatePaymentIntent(...args),
  getPayment: (...args: unknown[]) => mockGetPayment(...args),
}));

jest.mock('@stripe/stripe-react-native', () => ({
  useStripe: () => ({
    initPaymentSheet: mockInitPaymentSheet,
    presentPaymentSheet: mockPresentPaymentSheet,
  }),
}));

const mockConfig = config as typeof config & {
  EXPO_PUBLIC_API_MODE: 'mock' | 'http';
  EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY?: string;
};

describe('useStripeCheckout', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    mockConfig.EXPO_PUBLIC_API_MODE = 'mock';
    mockConfig.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY = undefined;
    mockCreatePaymentIntent.mockResolvedValue({
      paymentId: 'payment-1',
      intentId: 'pi_mock',
      clientSecret: 'pi_mock_secret',
      ephemeralKey: 'ek_mock',
      customerId: 'cus_mock',
    });
    mockGetPayment.mockResolvedValue({
      paymentId: 'payment-1',
      stripePaymentId: 'pi_mock',
      userId: 'user-1',
      parkingId: 'parking-1',
      amountCents: 1200,
      currency: 'EUR',
      status: 'paid',
      createdAt: '2026-05-13T10:00:00Z',
    });
    mockInitPaymentSheet.mockResolvedValue({});
    mockPresentPaymentSheet.mockResolvedValue({});
  });

  it('completes mock checkout without opening Stripe PaymentSheet', async () => {
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        bookingId: 'booking-1',
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(checkout).toEqual({ paymentId: 'payment-1', status: 'paid' });
    expect(mockCreatePaymentIntent).toHaveBeenCalledWith({
      amountCents: 1200,
      bookingId: 'booking-1',
      currency: 'EUR',
      parkingId: 'parking-1',
    });
    expect(mockGetPayment).toHaveBeenCalledWith({ paymentId: 'payment-1' });
    expect(mockInitPaymentSheet).not.toHaveBeenCalled();
    expect(mockPresentPaymentSheet).not.toHaveBeenCalled();
    expect(result.current.errorMessage).toBeNull();
  });

  it('resets processing and error state after a failed checkout', async () => {
    mockCreatePaymentIntent.mockRejectedValueOnce(new Error('Payment failed'));
    const { result } = renderHook(() => useStripeCheckout());

    await act(async () => {
      await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(result.current.errorMessage).toBe('Payment failed');

    act(() => {
      result.current.reset();
    });

    expect(result.current.errorMessage).toBeNull();
    expect(result.current.isProcessing).toBe(false);
  });

  it('falls back to the intent payment id when mock payment polling has no id', async () => {
    mockGetPayment.mockResolvedValueOnce({
      paymentId: '',
      stripePaymentId: 'pi_mock',
      userId: 'user-1',
      parkingId: 'parking-1',
      amountCents: 1200,
      currency: 'EUR',
      status: 'paid',
      createdAt: '2026-05-13T10:00:00Z',
    });
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(checkout).toEqual({ paymentId: 'payment-1', status: 'paid' });
  });

  it('does not create an HTTP payment when Stripe is not configured', async () => {
    mockConfig.EXPO_PUBLIC_API_MODE = 'http';
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(checkout).toBeNull();
    expect(result.current.errorMessage).toBe('Stripe publishable key is not configured.');
    expect(mockCreatePaymentIntent).not.toHaveBeenCalled();
    expect(mockInitPaymentSheet).not.toHaveBeenCalled();
    expect(mockPresentPaymentSheet).not.toHaveBeenCalled();
  });

  it('initializes and presents Stripe PaymentSheet in HTTP mode', async () => {
    mockConfig.EXPO_PUBLIC_API_MODE = 'http';
    mockConfig.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY = 'pk_test_123';
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
        merchantDisplayName: 'Garage Central',
      });
    });

    expect(checkout).toEqual({ paymentId: 'payment-1', status: 'paid' });
    expect(mockCreatePaymentIntent).toHaveBeenCalledWith({
      amountCents: 1200,
      currency: 'EUR',
      parkingId: 'parking-1',
    });
    expect(mockInitPaymentSheet).toHaveBeenCalledWith(
      expect.objectContaining({
        merchantDisplayName: 'Garage Central',
        customerId: 'cus_mock',
        customerEphemeralKeySecret: 'ek_mock',
        paymentIntentClientSecret: 'pi_mock_secret',
        allowsDelayedPaymentMethods: false,
        returnURL: 'com.dimondev.parkly://stripe-redirect',
      }),
    );
    expect(mockPresentPaymentSheet).toHaveBeenCalledTimes(1);
    expect(mockGetPayment).toHaveBeenCalledWith({ paymentId: 'payment-1' });
    expect(result.current.errorMessage).toBeNull();
  });

  it('uses default merchant display name and intent id fallback in HTTP mode', async () => {
    mockConfig.EXPO_PUBLIC_API_MODE = 'http';
    mockConfig.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY = 'pk_test_123';
    mockGetPayment.mockResolvedValueOnce({
      paymentId: '',
      stripePaymentId: 'pi_mock',
      userId: 'user-1',
      parkingId: 'parking-1',
      amountCents: 1200,
      currency: 'EUR',
      status: 'paid',
      createdAt: '2026-05-13T10:00:00Z',
    });
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(checkout).toEqual({ paymentId: 'payment-1', status: 'paid' });
    expect(mockInitPaymentSheet).toHaveBeenCalledWith(
      expect.objectContaining({
        merchantDisplayName: 'Parkly',
      }),
    );
  });

  it('surfaces Stripe initialization errors and does not present the sheet', async () => {
    mockConfig.EXPO_PUBLIC_API_MODE = 'http';
    mockConfig.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY = 'pk_test_123';
    mockInitPaymentSheet.mockResolvedValueOnce({
      error: { message: 'PaymentSheet setup failed' },
    });
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(checkout).toBeNull();
    expect(result.current.errorMessage).toBe('PaymentSheet setup failed');
    expect(mockPresentPaymentSheet).not.toHaveBeenCalled();
    expect(mockGetPayment).not.toHaveBeenCalled();
  });

  it('surfaces Stripe presentation errors and skips payment polling', async () => {
    mockConfig.EXPO_PUBLIC_API_MODE = 'http';
    mockConfig.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY = 'pk_test_123';
    mockPresentPaymentSheet.mockResolvedValueOnce({
      error: { message: 'Payment was canceled' },
    });
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(checkout).toBeNull();
    expect(result.current.errorMessage).toBe('Payment was canceled');
    expect(mockGetPayment).not.toHaveBeenCalled();
  });

  it('treats a completed PaymentSheet as paid when payment polling fails', async () => {
    mockConfig.EXPO_PUBLIC_API_MODE = 'http';
    mockConfig.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY = 'pk_test_123';
    mockGetPayment.mockRejectedValueOnce(new Error('Webhook status not ready'));
    const { result } = renderHook(() => useStripeCheckout());
    let checkout: Awaited<ReturnType<typeof result.current.startCheckout>> = null;

    await act(async () => {
      checkout = await result.current.startCheckout({
        amountCents: 1200,
        currency: 'EUR',
        parkingId: 'parking-1',
      });
    });

    expect(checkout).toEqual({ paymentId: 'payment-1', status: 'paid' });
    expect(mockPresentPaymentSheet).toHaveBeenCalledTimes(1);
    expect(mockGetPayment).toHaveBeenCalledWith({ paymentId: 'payment-1' });
    expect(result.current.errorMessage).toBeNull();
  });
});
