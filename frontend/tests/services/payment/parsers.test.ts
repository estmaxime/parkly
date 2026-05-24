import { parseCreatePaymentResponse, parseGetPaymentResponse } from '@/services/payment/parsers';

describe('payment response parsers', () => {
  it('parses the backend create payment response from attached payloads', () => {
    expect(
      parseCreatePaymentResponse({
        message: 'payment created',
        attached: {
          payment_id: 'payment-1',
          intent_id: 'pi_123',
          client_secret: 'pi_123_secret_abc',
          ephemeral_key: 'ek_test_123',
          customer_id: 'cus_123',
        },
      }),
    ).toEqual({
      paymentId: 'payment-1',
      intentId: 'pi_123',
      clientSecret: 'pi_123_secret_abc',
      ephemeralKey: 'ek_test_123',
      customerId: 'cus_123',
    });
  });

  it('accepts camelCase create payment fields from direct payloads', () => {
    expect(
      parseCreatePaymentResponse({
        paymentId: 'payment-2',
        intentId: 'pi_456',
        clientSecret: 'pi_456_secret_def',
        ephemeralKey: 'ek_test_456',
        customerId: 'cus_456',
      }),
    ).toEqual({
      paymentId: 'payment-2',
      intentId: 'pi_456',
      clientSecret: 'pi_456_secret_def',
      ephemeralKey: 'ek_test_456',
      customerId: 'cus_456',
    });
  });

  it('parses payment details with snake_case backend fields', () => {
    expect(
      parseGetPaymentResponse({
        attached: {
          id: 'payment-1',
          stripe_payment_intent_id: 'pi_123',
          user_id: 'user-1',
          parking_id: 'parking-1',
          price_cents: 1250,
          status: 'paid',
          created_at: '2026-05-13T10:00:00Z',
        },
      }),
    ).toEqual({
      paymentId: 'payment-1',
      stripePaymentId: 'pi_123',
      userId: 'user-1',
      parkingId: 'parking-1',
      amountCents: 1250,
      currency: 'EUR',
      status: 'paid',
      createdAt: '2026-05-13T10:00:00Z',
    });
  });

  it('parses payment details with camelCase fallback fields', () => {
    expect(
      parseGetPaymentResponse({
        paymentId: 'payment-2',
        stripePaymentId: 'pi_456',
        userId: 'user-2',
        parkingId: 'parking-2',
        amountCents: 2500,
        currency: 'USD',
        status: 'failed',
        createdAt: '2026-05-14T10:00:00Z',
      }),
    ).toEqual({
      paymentId: 'payment-2',
      stripePaymentId: 'pi_456',
      userId: 'user-2',
      parkingId: 'parking-2',
      amountCents: 2500,
      currency: 'USD',
      status: 'failed',
      createdAt: '2026-05-14T10:00:00Z',
    });
  });

  it('falls back safely when optional or invalid fields are missing', () => {
    expect(
      parseGetPaymentResponse({
        attached: {
          payment_id: 'payment-3',
          status: 'unknown-from-backend',
          amount_cents: Number.NaN,
        },
      }),
    ).toEqual({
      paymentId: 'payment-3',
      stripePaymentId: null,
      userId: '',
      parkingId: null,
      amountCents: 0,
      currency: 'EUR',
      status: 'pending',
      createdAt: '',
    });
  });

  it('falls back safely when payloads are not records', () => {
    expect(parseCreatePaymentResponse(null)).toEqual({
      paymentId: '',
      intentId: '',
      clientSecret: '',
      ephemeralKey: '',
      customerId: '',
    });

    expect(parseGetPaymentResponse(undefined)).toEqual({
      paymentId: '',
      stripePaymentId: null,
      userId: '',
      parkingId: null,
      amountCents: 0,
      currency: 'EUR',
      status: 'pending',
      createdAt: '',
    });
  });
});
