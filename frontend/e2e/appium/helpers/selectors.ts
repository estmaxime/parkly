import { $ } from '@wdio/globals';

import { APP_ID, WAIT_TIMEOUT_MS } from '../wdio.shared.conf';
import { appiumBrowser as browser } from './appium-browser';

const DEFAULT_TIMEOUT_MS = WAIT_TIMEOUT_MS;
const POLL_INTERVAL_MS = 250;

type WaitOptions = {
  timeout?: number;
};

type ScrollOptions = WaitOptions & {
  finalTimeout?: number;
  maxScrolls?: number;
};

type HideKeyboardOptions = {
  useNativeDismiss?: boolean;
};

function escapeForAndroidUiSelector(value: string) {
  return value.replace(/\\/g, '\\\\').replace(/"/g, '\\"');
}

function escapeForIosPredicate(value: string) {
  return value.replace(/\\/g, '\\\\').replace(/'/g, "\\'");
}

export function testIdSelectors(testId: string) {
  if (browser.isIOS) {
    return [`~${testId}`, `id=${testId}`];
  }

  const escaped = escapeForAndroidUiSelector(`${APP_ID}:id/${testId}`);

  return [
    `id=${APP_ID}:id/${testId}`,
    `android=new UiSelector().resourceId("${escaped}")`,
    `~${testId}`,
    `id=${testId}`,
  ];
}

function textSelectors(text: string) {
  if (browser.isIOS) {
    const escaped = escapeForIosPredicate(text);

    return [
      `-ios predicate string:${[
        `name == '${escaped}'`,
        `label == '${escaped}'`,
        `value == '${escaped}'`,
        `name CONTAINS '${escaped}'`,
        `label CONTAINS '${escaped}'`,
        `value CONTAINS '${escaped}'`,
      ].join(' OR ')}`,
    ];
  }

  const escaped = escapeForAndroidUiSelector(text);

  return [
    `android=new UiSelector().text("${escaped}")`,
    `android=new UiSelector().description("${escaped}")`,
  ];
}

async function firstExisting(selectors: readonly string[]) {
  for (const selector of selectors) {
    const element = await $(selector);

    if (await element.isExisting()) {
      return element;
    }
  }

  return null;
}

async function findVisible(selectors: readonly string[]) {
  for (const selector of selectors) {
    const element = await $(selector);

    if ((await element.isExisting()) && (await element.isDisplayed())) {
      return element;
    }
  }

  return null;
}

async function waitForAny(selectors: readonly string[], options: WaitOptions = {}) {
  const timeout = options.timeout ?? DEFAULT_TIMEOUT_MS;
  const deadline = Date.now() + timeout;

  while (Date.now() < deadline) {
    const element = await findVisible(selectors);

    if (element) {
      return element;
    }

    await browser.pause(POLL_INTERVAL_MS);
  }

  throw new Error(`Timed out after ${timeout}ms waiting for selectors: ${selectors.join(', ')}`);
}

export async function waitForTestId(testId: string, options: WaitOptions = {}) {
  return waitForAny(testIdSelectors(testId), options);
}

export async function waitForTestIdToDisappear(testId: string, options: WaitOptions = {}) {
  const timeout = options.timeout ?? DEFAULT_TIMEOUT_MS;
  const deadline = Date.now() + timeout;

  while (Date.now() < deadline) {
    if (!(await findVisible(testIdSelectors(testId)))) {
      return;
    }

    await browser.pause(POLL_INTERVAL_MS);
  }

  throw new Error(`Timed out after ${timeout}ms waiting for testID to disappear: ${testId}`);
}

export async function waitForAnyTestId(testIds: readonly string[], options: WaitOptions = {}) {
  return waitForAny(
    testIds.flatMap((testId) => testIdSelectors(testId)),
    options,
  );
}

export async function waitForText(text: string, options: WaitOptions = {}) {
  return waitForAny(textSelectors(text), options);
}

export async function isTestIdVisible(testId: string) {
  return Boolean(await findVisible(testIdSelectors(testId)));
}

export async function tapTestId(testId: string, options: WaitOptions = {}) {
  const timeout = options.timeout ?? DEFAULT_TIMEOUT_MS;
  const deadline = Date.now() + timeout;
  const selectors = testIdSelectors(testId);

  while (Date.now() < deadline) {
    const element = await findVisible(selectors);

    if (element) {
      const isEnabled = await element.isEnabled().catch(() => true);

      if (isEnabled) {
        if (browser.isIOS) {
          const location = await element.getLocation();
          const size = await element.getSize();
          await tapScreenPoint(
            Math.floor(location.x + size.width / 2),
            Math.floor(location.y + size.height / 2),
          );
        } else {
          await element.click();
        }

        return element;
      }
    }

    await browser.pause(POLL_INTERVAL_MS);
  }

  throw new Error(`Timed out after ${timeout}ms waiting for enabled testID: ${testId}`);
}

export async function tapText(text: string, options: WaitOptions = {}) {
  const element = await waitForText(text, options);
  await element.click();
  return element;
}

export async function setSwitchTestId(testId: string, enabled: boolean, options: WaitOptions = {}) {
  const element = await waitForTestId(testId, options);

  if (browser.isIOS) {
    await element.setValue(enabled ? '1' : '0');
    return element;
  }

  const checked = await element.getAttribute('checked');
  if ((checked === 'true') !== enabled) {
    await element.click();
  }

  return element;
}

export async function typeIntoTestId(testId: string, value: string, options: WaitOptions = {}) {
  const element = await waitForTestId(testId, options);
  await element.click();

  try {
    await element.clearValue();
  } catch {
    await element.setValue('');
  }

  await element.setValue(value);
  return element;
}

export async function hideKeyboardIfOpen(options: HideKeyboardOptions = {}) {
  if (browser.isIOS) {
    await hideIosKeyboardIfOpen(options);
    return;
  }

  try {
    await browser.hideKeyboard();
  } catch {
    // The keyboard is already closed, or this platform does not expose hideKeyboard here.
  }
}

async function isIosKeyboardShown() {
  try {
    return Boolean(await browser.execute('mobile: isKeyboardShown'));
  } catch {
    return false;
  }
}

async function tapScreenPoint(x: number, y: number) {
  await browser
    .action('pointer')
    .move({ duration: 0, x, y })
    .down({ button: 0 })
    .up({ button: 0 })
    .perform();
}

async function hideIosKeyboardIfOpen(options: HideKeyboardOptions) {
  if (!(await isIosKeyboardShown())) {
    return;
  }

  if (options.useNativeDismiss) {
    try {
      await browser.execute('mobile: hideKeyboard', { keys: ['search', 'Search', 'done'] });
      await browser.pause(250);
      if (!(await isIosKeyboardShown())) {
        return;
      }
    } catch {
      // Fall back to tapping outside the keyboard.
    }
  }

  const { height, width } = await browser.getWindowSize();
  for (const yRatio of [0.12, 0.35]) {
    await tapScreenPoint(Math.floor(width / 2), Math.floor(height * yRatio));
    await browser.pause(250);

    if (!(await isIosKeyboardShown())) {
      return;
    }
  }
}

async function swipeUp() {
  const { height, width } = await browser.getWindowSize();
  const x = Math.floor(width / 2);
  const startY = Math.floor(height * 0.78);
  const endY = Math.floor(height * 0.28);

  await browser
    .action('pointer')
    .move({ duration: 0, x, y: startY })
    .down({ button: 0 })
    .move({ duration: 450, x, y: endY })
    .up({ button: 0 })
    .perform();
}

export async function scrollToTestId(testId: string, options: ScrollOptions = {}) {
  const maxScrolls = options.maxScrolls ?? 6;
  const timeout = options.timeout ?? 1500;

  for (let index = 0; index <= maxScrolls; index += 1) {
    if (await isTestIdVisible(testId)) {
      return waitForTestId(testId, { timeout });
    }

    await swipeUp();
    await browser.pause(250);
  }

  return waitForTestId(testId, { timeout: options.finalTimeout ?? DEFAULT_TIMEOUT_MS });
}

export async function optionalTapText(text: string) {
  const element = await firstExisting(textSelectors(text));

  if (element && (await element.isDisplayed())) {
    await element.click();
    return true;
  }

  return false;
}
