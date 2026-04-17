import React from 'react';
import { Provider } from 'react-redux';
import { PersistGate } from 'redux-persist/integration/react';

import { setHydrated } from '@/store/slices/auth-slice';
import { persistor, store } from '@/store/store';

interface Props {
  children: React.ReactNode;
}

function handleBeforeLift(): void {
  store.dispatch(setHydrated());
}

export function StoreProvider({ children }: Props) {
  return (
    <Provider store={store}>
      <PersistGate loading={null} persistor={persistor} onBeforeLift={handleBeforeLift}>
        {children}
      </PersistGate>
    </Provider>
  );
}
