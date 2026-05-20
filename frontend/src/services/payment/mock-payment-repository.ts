import { MOCK_DELAY_MS, MOCK_PAYMENT } from './constants';
import type {
  CreatePaymentIntentInput,
  CreatePaymentResponse,
  GetPaymentInput,
  GetPaymentResponse,
  PaymentRepository,
} from './types';

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export class MockPaymentRepository implements PaymentRepository {
  async createPaymentIntent(input: CreatePaymentIntentInput): Promise<CreatePaymentResponse> {
    await delay(MOCK_DELAY_MS);

    if (input.amountCents <= 0) {
      throw new Error('Payment amount must be positive');
    }

    return {
      paymentId: `mock-payment-${Date.now()}`,
      intentId: `pi_mock_${Date.now()}`,
      clientSecret: `pi_mock_${Date.now()}_secret_mock`,
      ephemeralKey: `ek_mock_${Date.now()}`,
      customerId: 'cus_mock_123',
    };
  }

  async getPayment(input: GetPaymentInput): Promise<GetPaymentResponse> {
    await delay(MOCK_DELAY_MS);

    return {
      ...MOCK_PAYMENT,
      paymentId: input.paymentId,
    };
  }
}
