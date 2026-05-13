import type { GetPaymentResponse, PaymentStatus } from './types';

export const PAYMENTS_PATH = '/payments';
export const DEFAULT_PAYMENT_CURRENCY = 'EUR';
export const MOCK_DELAY_MS = 700;
export const DEFAULT_MERCHANT_DISPLAY_NAME = 'Parkly';

export const PAYMENT_STATUS_VALUES: readonly PaymentStatus[] = [
  'pending',
  'paid',
  'failed',
  'refunded',
  'cancelled',
];

export const MOCK_PAYMENT: GetPaymentResponse = {
  paymentId: 'mock-payment-1',
  stripePaymentId: 'pi_mock_123',
  userId: 'mock-user-1',
  parkingId: 'mock-parking-1',
  amountCents: 1200,
  currency: DEFAULT_PAYMENT_CURRENCY,
  status: 'paid',
  createdAt: '2026-05-13T10:00:00Z',
};
