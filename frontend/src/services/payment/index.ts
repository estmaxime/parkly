import { createRepositoryAccessor, withReportedServiceError } from '@/services/utils';

import { MockPaymentRepository } from './mock-payment-repository';
import { HttpPaymentRepository } from './payment-repository';
import type {
  CreatePaymentIntentInput,
  CreatePaymentResponse,
  GetPaymentInput,
  GetPaymentResponse,
  PaymentRepository,
} from './types';

export type {
  CheckoutResult,
  CreatePaymentIntentInput,
  CreatePaymentResponse,
  GetPaymentInput,
  GetPaymentResponse,
  PaymentRepository,
  PaymentStatus,
} from './types';

const repositoryAccessor = createRepositoryAccessor<PaymentRepository>({
  createHttp: (dispatch) => new HttpPaymentRepository(dispatch),
  createMock: () => new MockPaymentRepository(),
});

export function getPaymentRepository(): PaymentRepository {
  return repositoryAccessor.get();
}

export async function createPaymentIntent(
  input: CreatePaymentIntentInput,
): Promise<CreatePaymentResponse> {
  return withReportedServiceError('payment/createPaymentIntent', () =>
    getPaymentRepository().createPaymentIntent(input),
  );
}

export async function getPayment(input: GetPaymentInput): Promise<GetPaymentResponse> {
  return withReportedServiceError('payment/getPayment', () =>
    getPaymentRepository().getPayment(input),
  );
}

export function _resetPaymentRepository(): void {
  repositoryAccessor.reset();
}
