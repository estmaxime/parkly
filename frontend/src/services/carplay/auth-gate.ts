interface AuthSnapshot {
  isHydrated: boolean;
  /**
   * True only when the user has a valid signed-in session — i.e. an access
   * token is present **and** the auth slice's status is `'authenticated'`.
   *
   * Checking just `accessToken != null` is not enough: the slice keeps a
   * stale token in `'error'`/`'idle'` states (e.g. after a failed sign-in
   * retry, or after the server invalidated the token between sessions),
   * which would let CarPlay fire doomed API calls.
   */
  hasToken: boolean;
}

interface AuthAwareState {
  auth?: {
    isHydrated?: boolean;
    accessToken?: string | null;
    status?: 'idle' | 'loading' | 'authenticated' | 'error';
  };
}

/**
 * Minimal redux-store shape the gate actually depends on. Keeping it narrow
 * means the gate factory works against any object exposing these two methods,
 * which makes tests trivial and keeps the redux-toolkit type surface out of
 * this module.
 */
interface SubscribableStore<S> {
  getState(): S;
  subscribe(listener: () => void): () => void;
}

export interface AuthGate {
  read(): AuthSnapshot;
  subscribe(listener: (snapshot: AuthSnapshot) => void): () => void;
}

function snapshotOf(state: AuthAwareState): AuthSnapshot {
  const auth = state.auth;
  return {
    isHydrated: auth?.isHydrated === true,
    hasToken: auth?.status === 'authenticated' && auth.accessToken != null,
  };
}

function snapshotsEqual(a: AuthSnapshot, b: AuthSnapshot): boolean {
  return a.isHydrated === b.isHydrated && a.hasToken === b.hasToken;
}

/**
 * Wraps a redux store to expose only the auth signals CarPlay needs, with
 * change-deduping so we don't refresh CarPlay on every unrelated dispatch.
 */
export function createReduxAuthGate(store: SubscribableStore<AuthAwareState>): AuthGate {
  return {
    read: () => snapshotOf(store.getState()),
    subscribe: (listener) => {
      let last = snapshotOf(store.getState());
      return store.subscribe(() => {
        const next = snapshotOf(store.getState());
        if (snapshotsEqual(last, next)) return;
        last = next;
        listener(next);
      });
    },
  };
}
