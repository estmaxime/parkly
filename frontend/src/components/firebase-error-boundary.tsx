import React from 'react';

import { ErrorBoundary } from '@/components/error-boundary';

interface FirebaseErrorBoundaryProps {
  children: React.ReactNode;
}

export const FirebaseErrorBoundary: React.FC<FirebaseErrorBoundaryProps> = ({ children }) => {
  return <ErrorBoundary>{children}</ErrorBoundary>;
};
