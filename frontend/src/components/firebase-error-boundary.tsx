import React from 'react';

import { ErrorBoundary } from '@/components/error-boundary';
import { reportError } from '@/services/firebase/utils';

interface FirebaseErrorBoundaryProps {
  children: React.ReactNode;
}

export const FirebaseErrorBoundary: React.FC<FirebaseErrorBoundaryProps> = ({ children }) => {
  const handleError = (error: Error, errorInfo: React.ErrorInfo) => {
    // Report through the shared error pipeline
    reportError(error, `ErrorBoundary: ${errorInfo.componentStack}`);
  };

  return <ErrorBoundary onError={handleError}>{children}</ErrorBoundary>;
};
