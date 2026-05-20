import { unwrapApiData } from '@/services/utils';
import { paymentApi } from '@/store/api/payment-api';
import type { AppDispatch } from '@/store/store';

import type {
  CreatePaymentIntentInput,
  CreatePaymentResponse,
  GetPaymentInput,
  GetPaymentResponse,
  PaymentRepository,
} from './types';

export class HttpPaymentRepository implements PaymentRepository {
  constructor(private readonly dispatch: AppDispatch) {}

  async createPaymentIntent(input: CreatePaymentIntentInput): Promise<CreatePaymentResponse> {
    const result = await this.dispatch(paymentApi.endpoints.createPaymentIntent.initiate(input));
    return unwrapApiData(result, 'Unable to create payment intent');
  }

  async getPayment(input: GetPaymentInput): Promise<GetPaymentResponse> {
    const result = await this.dispatch(
      paymentApi.endpoints.getPayment.initiate(input, {
        subscribe: false,
        forceRefetch: true,
      }),
    );
    return unwrapApiData(result, 'Unable to fetch payment');
  }
}
