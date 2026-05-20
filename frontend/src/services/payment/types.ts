import type { AppDispatch } from '@/store/store';

export type PaymentStatus = 'pending' | 'paid' | 'failed' | 'refunded' | 'cancelled';

export interface CreatePaymentIntentInput {
  amountCents: number;
  bookingId?: string;
  currency: string;
  parkingId?: string;
}

export interface GetPaymentInput {
  paymentId: string;
}

export interface CreatePaymentResponse {
  paymentId: string;
  intentId: string;
  clientSecret: string;
  ephemeralKey: string;
  customerId: string;
}

export interface GetPaymentResponse {
  paymentId: string;
  stripePaymentId: string | null;
  userId: string;
  parkingId: string | null;
  amountCents: number;
  currency: string;
  status: PaymentStatus;
  createdAt: string;
}

export interface CheckoutResult {
  paymentId: string;
  status: PaymentStatus;
}

export interface PaymentRepository {
  createPaymentIntent(input: CreatePaymentIntentInput): Promise<CreatePaymentResponse>;
  getPayment(input: GetPaymentInput): Promise<GetPaymentResponse>;
}

export type PaymentRepositoryFactory = (dispatch: AppDispatch) => PaymentRepository;
