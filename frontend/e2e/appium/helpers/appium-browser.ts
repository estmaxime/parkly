import { browser } from '@wdio/globals';

type PointerAction = {
  down(input: { button: number }): PointerAction;
  move(input: { duration: number; x: number; y: number }): PointerAction;
  perform(): Promise<void>;
  up(input: { button: number }): PointerAction;
};

type AppiumBrowser = {
  action(type: 'pointer'): PointerAction;
  execute(command: string, args?: unknown): Promise<unknown>;
  getWindowSize(): Promise<{ height: number; width: number }>;
  hideKeyboard(): Promise<void>;
  isAndroid: boolean;
  isIOS: boolean;
  pause(milliseconds?: number): Promise<void>;
  reloadSession(): Promise<string>;
  url(url: string): Promise<void>;
};

export const appiumBrowser = browser as unknown as AppiumBrowser;
