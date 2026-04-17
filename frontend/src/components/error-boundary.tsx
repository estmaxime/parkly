import React from 'react';
import { Text, TouchableOpacity, View } from 'react-native';

import { reportError } from '@/services/firebase/utils';
import { logger } from '@/utils/logger';

interface Props {
  children: React.ReactNode;
  onError?: (error: Error, errorInfo: React.ErrorInfo) => void;
}

interface State {
  hasError: boolean;
  message: string;
}

export class ErrorBoundary extends React.Component<Props, State> {
  state: State = { hasError: false, message: '' };

  static getDerivedStateFromError(error: unknown): State {
    const message = error instanceof Error ? error.message : 'An unexpected error occurred';
    return { hasError: true, message };
  }

  componentDidCatch(error: Error, info: React.ErrorInfo): void {
    logger.error('Unhandled render error:', error, info.componentStack);

    // Report through the shared error pipeline
    reportError(error, `ErrorBoundary: ${info.componentStack}`);

    // Call the optional onError prop if provided
    if (this.props.onError) {
      this.props.onError(error, info);
    }
  }

  handleReset = (): void => {
    this.setState({ hasError: false, message: '' });
  };

  render(): React.ReactNode {
    if (this.state.hasError) {
      return (
        <View className="flex-1 items-center justify-center bg-parkly-bg p-6">
          <Text className="mb-3 text-xl font-bold text-white">Something went wrong</Text>
          <Text className="mb-6 text-center text-sm text-parkly-text-secondary">
            {this.state.message}
          </Text>
          <TouchableOpacity
            className="rounded-parkly bg-parkly-accent px-6 py-3"
            onPress={this.handleReset}
          >
            <Text className="font-semibold text-white">Try again</Text>
          </TouchableOpacity>
        </View>
      );
    }

    return this.props.children;
  }
}
