import { useStripe } from '@stripe/stripe-react-native';
import { useCallback, useState } from 'react';

import { config } from '@/config/env';
import {
  type CheckoutResult,
  createPaymentIntent,
  type CreatePaymentIntentInput,
  getPayment,
} from '@/services/payment';
import { DEFAULT_MERCHANT_DISPLAY_NAME } from '@/services/payment/constants';
import { normalizeError } from '@/utils/error';

interface StartCheckoutOptions extends CreatePaymentIntentInput {
  /** Override merchant name shown on the PaymentSheet. */
  merchantDisplayName?: string;
}

interface UseStripeCheckoutResult {
  isProcessing: boolean;
  errorMessage: string | null;
  startCheckout: (input: StartCheckoutOptions) => Promise<CheckoutResult | null>;
  reset: () => void;
}

export function useStripeCheckout(): UseStripeCheckoutResult {
  const { initPaymentSheet, presentPaymentSheet } = useStripe();
  const [isProcessing, setIsProcessing] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const usesStripePaymentSheet = config.EXPO_PUBLIC_API_MODE === 'http';

  const reset = useCallback(() => {
    setErrorMessage(null);
    setIsProcessing(false);
  }, []);

  const startCheckout = useCallback(
    async (input: StartCheckoutOptions): Promise<CheckoutResult | null> => {
      setIsProcessing(true);
      setErrorMessage(null);

      try {
        if (usesStripePaymentSheet && !config.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY) {
          throw new Error('Stripe publishable key is not configured.');
        }

        const paymentInput: CreatePaymentIntentInput = {
          amountCents: input.amountCents,
          currency: input.currency,
          parkingId: input.parkingId,
        };
        if (input.bookingId) {
          paymentInput.bookingId = input.bookingId;
        }

        const intent = await createPaymentIntent(paymentInput);

        if (!usesStripePaymentSheet) {
          const payment = await getPayment({ paymentId: intent.paymentId });
          return {
            paymentId: payment.paymentId || intent.paymentId,
            status: payment.status,
          };
        }

        const initResult = await initPaymentSheet({
          merchantDisplayName: input.merchantDisplayName ?? DEFAULT_MERCHANT_DISPLAY_NAME,
          customerId: intent.customerId,
          customerEphemeralKeySecret: intent.ephemeralKey,
          paymentIntentClientSecret: intent.clientSecret,
          allowsDelayedPaymentMethods: false,
          returnURL: 'com.dimondev.parkly://stripe-redirect',
          appearance: {
            colors: { primary: '#38FF14' },
          },
          applePay: { merchantCountryCode: 'SK' },
          googlePay: {
            merchantCountryCode: 'SK',
            currencyCode: input.currency,
            testEnv: config.EXPO_PUBLIC_APP_ENV !== 'production',
          },
        });

        if (initResult.error) {
          throw new Error(initResult.error.message);
        }

        const presentResult = await presentPaymentSheet();
        if (presentResult.error) {
          throw new Error(presentResult.error.message);
        }

        try {
          const payment = await getPayment({ paymentId: intent.paymentId });
          return {
            paymentId: payment.paymentId || intent.paymentId,
            status: payment.status,
          };
        } catch {
          return {
            paymentId: intent.paymentId,
            status: 'paid',
          };
        }
      } catch (error) {
        setErrorMessage(normalizeError(error).message);
        return null;
      } finally {
        setIsProcessing(false);
      }
    },
    [initPaymentSheet, presentPaymentSheet, usesStripePaymentSheet],
  );

  return { isProcessing, errorMessage, startCheckout, reset };
}
