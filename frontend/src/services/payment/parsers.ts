import { PAYMENT_STATUS_VALUES } from './constants';
import type { CreatePaymentResponse, GetPaymentResponse, PaymentStatus } from './types';

function asRecord(value: unknown): Record<string, unknown> | null {
  return value && typeof value === 'object' ? (value as Record<string, unknown>) : null;
}

function unwrapAttached(payload: unknown): Record<string, unknown> | null {
  const root = asRecord(payload);
  if (!root) {
    return null;
  }

  const attached = asRecord(root.attached);
  return attached ?? root;
}

function pickString(record: Record<string, unknown>, keys: string[]): string {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.length > 0) {
      return value;
    }
  }

  return '';
}

function pickOptionalString(record: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.length > 0) {
      return value;
    }
  }

  return null;
}

function pickNumber(record: Record<string, unknown>, keys: string[]): number {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'number' && Number.isFinite(value)) {
      return value;
    }
  }

  return 0;
}

function pickPaymentStatus(record: Record<string, unknown>): PaymentStatus {
  const raw = pickString(record, ['status']);
  return (PAYMENT_STATUS_VALUES as readonly string[]).includes(raw)
    ? (raw as PaymentStatus)
    : 'pending';
}

export function parseCreatePaymentResponse(payload: unknown): CreatePaymentResponse {
  const root = unwrapAttached(payload) ?? {};

  return {
    paymentId: pickString(root, ['payment_id', 'paymentId']),
    intentId: pickString(root, ['intent_id', 'intentId']),
    clientSecret: pickString(root, ['client_secret', 'clientSecret']),
    ephemeralKey: pickString(root, ['ephemeral_key', 'ephemeralKey']),
    customerId: pickString(root, ['customer_id', 'customerId']),
  };
}

export function parseGetPaymentResponse(payload: unknown): GetPaymentResponse {
  const root = unwrapAttached(payload) ?? {};

  return {
    paymentId: pickString(root, ['id', 'payment_id', 'paymentId']),
    stripePaymentId: pickOptionalString(root, [
      'stripe_payment_intent_id',
      'stripePaymentIntentId',
      'stripe_payment_id',
      'stripePaymentId',
    ]),
    userId: pickString(root, ['user_id', 'userId']),
    parkingId: pickOptionalString(root, ['parking_id', 'parkingId']),
    amountCents: pickNumber(root, ['price_cents', 'amount_cents', 'priceCents', 'amountCents']),
    currency: pickString(root, ['currency']) || 'EUR',
    status: pickPaymentStatus(root),
    createdAt: pickString(root, ['created_at', 'createdAt']),
  };
}
