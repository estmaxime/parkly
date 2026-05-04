import { createReduxAuthGate } from '@/services/carplay/auth-gate';

interface FakeAuthState {
  auth?: {
    isHydrated?: boolean;
    accessToken?: string | null;
    status?: 'idle' | 'loading' | 'authenticated' | 'error';
  };
}

interface FakeStore {
  state: FakeAuthState;
  listeners: (() => void)[];
  getState(): FakeAuthState;
  subscribe(listener: () => void): () => void;
  setState(next: FakeAuthState): void;
}

function createFakeStore(initial: FakeAuthState): FakeStore {
  const store: FakeStore = {
    state: initial,
    listeners: [],
    getState: () => store.state,
    subscribe: (listener) => {
      store.listeners.push(listener);
      return () => {
        store.listeners = store.listeners.filter((entry) => entry !== listener);
      };
    },
    setState: (next) => {
      store.state = next;
      store.listeners.forEach((listener) => listener());
    },
  };
  return store;
}

describe('createReduxAuthGate', () => {
  it('reads hasToken: true only when status is authenticated and a token is present', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'authenticated', accessToken: 'tok' },
    });
    const gate = createReduxAuthGate(store);

    expect(gate.read()).toEqual({ isHydrated: true, hasToken: true });
  });

  it('treats a missing auth slice as unhydrated and tokenless', () => {
    const store = createFakeStore({});
    const gate = createReduxAuthGate(store);

    expect(gate.read()).toEqual({ isHydrated: false, hasToken: false });
  });

  it('reports hasToken: false when status is error even if a stale token is present', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'error', accessToken: 'stale-token' },
    });
    const gate = createReduxAuthGate(store);

    expect(gate.read()).toEqual({ isHydrated: true, hasToken: false });
  });

  it('reports hasToken: false when status is idle even with a token', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'idle', accessToken: 'tok' },
    });
    const gate = createReduxAuthGate(store);

    expect(gate.read().hasToken).toBe(false);
  });

  it('reports hasToken: false when status is loading', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'loading', accessToken: null },
    });
    const gate = createReduxAuthGate(store);

    expect(gate.read().hasToken).toBe(false);
  });

  it('fires the listener when hasToken transitions to true', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'idle', accessToken: null },
    });
    const gate = createReduxAuthGate(store);
    const listener = jest.fn();

    gate.subscribe(listener);
    store.setState({
      auth: { isHydrated: true, status: 'authenticated', accessToken: 'new-token' },
    });

    expect(listener).toHaveBeenCalledTimes(1);
    expect(listener).toHaveBeenCalledWith({ isHydrated: true, hasToken: true });
  });

  it('fires the listener when status flips to error and the token becomes invalid', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'authenticated', accessToken: 'tok' },
    });
    const gate = createReduxAuthGate(store);
    const listener = jest.fn();

    gate.subscribe(listener);
    store.setState({
      auth: { isHydrated: true, status: 'error', accessToken: 'tok' },
    });

    expect(listener).toHaveBeenCalledTimes(1);
    expect(listener).toHaveBeenCalledWith({ isHydrated: true, hasToken: false });
  });

  it('does not fire the listener for unrelated state changes', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'authenticated', accessToken: 'tok' },
    });
    const gate = createReduxAuthGate(store);
    const listener = jest.fn();

    gate.subscribe(listener);
    store.setState({
      auth: { isHydrated: true, status: 'authenticated', accessToken: 'tok' },
    });

    expect(listener).not.toHaveBeenCalled();
  });

  it('returns an unsubscribe function that detaches the listener', () => {
    const store = createFakeStore({
      auth: { isHydrated: true, status: 'idle', accessToken: null },
    });
    const gate = createReduxAuthGate(store);
    const listener = jest.fn();

    const unsubscribe = gate.subscribe(listener);
    unsubscribe();
    store.setState({
      auth: { isHydrated: true, status: 'authenticated', accessToken: 'tok' },
    });

    expect(listener).not.toHaveBeenCalled();
  });
});
