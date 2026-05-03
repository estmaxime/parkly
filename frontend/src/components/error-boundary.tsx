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
    reportError(`ErrorBoundary: ${info.componentStack}`, error);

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
          <View
            accessibilityRole="alert"
            className="w-full max-w-[380px] rounded-[18px] border px-5 py-5"
            style={{
              backgroundColor: '#2B1414',
              borderColor: '#6B2A2A',
            }}
          >
            <Text className="text-[20px] font-bold text-white">Something went wrong</Text>
            <Text className="mt-2 text-[14px] leading-5 text-parkly-text-secondary">
              The app hit an unexpected issue. Try reloading this screen.
            </Text>
            <Text className="mt-3 text-[13px] leading-5 text-white">{this.state.message}</Text>

            <TouchableOpacity
              className="mt-5 items-center justify-center rounded-full bg-parkly-accent px-5 py-3"
              onPress={this.handleReset}
            >
              <Text className="font-semibold text-white">Reload screen</Text>
            </TouchableOpacity>
          </View>
        </View>
      );
    }

    return this.props.children;
  }
}
