import { configureStore } from '@reduxjs/toolkit';
import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { Provider } from 'react-redux';

import { ChatConnectionWarning } from '@/components/chat/chat-connection-warning';
import { DEFAULT_APPEARANCE_PREFERENCE } from '@/constants/theme';
import { themeReducer } from '@/store/slices/theme-slice';

function renderWarning(
  props: React.ComponentProps<typeof ChatConnectionWarning> = {
    connectionState: 'disconnected',
  },
) {
  const store = configureStore({
    reducer: { theme: themeReducer },
    preloadedState: {
      theme: {
        appearancePreference: DEFAULT_APPEARANCE_PREFERENCE,
        hasCustomAppearancePreference: false,
      },
    },
  });

  return render(
    <Provider store={store}>
      <ChatConnectionWarning {...props} />
    </Provider>,
  );
}

describe('ChatConnectionWarning', () => {
  it('renders a no-connection warning', () => {
    renderWarning({ connectionState: 'disconnected' });

    expect(screen.getByTestId('chat-connection-warning')).toBeTruthy();
    expect(screen.getByText('No connection')).toBeTruthy();
    expect(
      screen.getByText('You can keep writing. Messages will send when you are back online.'),
    ).toBeTruthy();
  });

  it('renders a pending sync warning while connected', () => {
    renderWarning({ connectionState: 'connected', hasPendingChanges: true });

    expect(screen.getByText('Syncing changes')).toBeTruthy();
  });

  it('does not render when chat is connected and there are no pending changes', () => {
    renderWarning({ connectionState: 'connected' });

    expect(screen.queryByTestId('chat-connection-warning')).toBeNull();
  });
});
