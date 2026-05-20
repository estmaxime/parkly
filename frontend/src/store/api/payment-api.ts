import { parseCreatePaymentResponse, parseGetPaymentResponse } from '@/services/payment/parsers';
import type {
  CreatePaymentIntentInput,
  CreatePaymentResponse,
  GetPaymentInput,
  GetPaymentResponse,
} from '@/services/payment/types';

import { baseApi } from './base-api';

interface CreatePaymentRequestBody {
  amount_cents: number;
  booking_id?: string;
  currency: string;
  parking_id?: string;
}

export const paymentApi = baseApi.injectEndpoints({
  endpoints: (build) => ({
    createPaymentIntent: build.mutation<CreatePaymentResponse, CreatePaymentIntentInput>({
      query: (input) => {
        const body: CreatePaymentRequestBody = {
          amount_cents: input.amountCents,
          currency: input.currency,
        };

        if (input.parkingId) {
          body.parking_id = input.parkingId;
        }
        if (input.bookingId) {
          body.booking_id = input.bookingId;
        }

        return {
          url: '/payments',
          method: 'POST',
          body,
        };
      },
      transformResponse: (payload: unknown) => parseCreatePaymentResponse(payload),
    }),
    getPayment: build.query<GetPaymentResponse, GetPaymentInput>({
      query: ({ paymentId }) => ({
        url: `/payments/${encodeURIComponent(paymentId)}`,
        method: 'GET',
      }),
      transformResponse: (payload: unknown) => parseGetPaymentResponse(payload),
    }),
  }),
});
