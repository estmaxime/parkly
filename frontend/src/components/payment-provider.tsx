import { StripeProvider } from '@stripe/stripe-react-native/src/components/StripeProvider';
import React from 'react';

import { config } from '@/config/env';
import { DEFAULT_MERCHANT_DISPLAY_NAME } from '@/services/payment/constants';

interface Props {
  children: React.ReactElement;
}

export function PaymentProvider({ children }: Props) {
  const publishableKey = config.EXPO_PUBLIC_STRIPE_PUBLISHABLE_KEY;

  if (!publishableKey) {
    return children;
  }

  return (
    <StripeProvider
      publishableKey={publishableKey}
      merchantIdentifier={config.EXPO_PUBLIC_STRIPE_MERCHANT_ID ?? DEFAULT_MERCHANT_DISPLAY_NAME}
      urlScheme="com.dimondev.parkly"
    >
      {children}
    </StripeProvider>
  );
}
