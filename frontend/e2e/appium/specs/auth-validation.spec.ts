import { restartAppExpectingLogin } from '../helpers/app';
import {
  hideKeyboardIfOpen,
  scrollToTestId,
  tapTestId,
  typeIntoTestId,
  waitForTestId,
  waitForText,
} from '../helpers/selectors';
import { screens } from '../screens/screen-ids';

describe('Parkly Appium auth validation UI', () => {
  before(async () => {
    await restartAppExpectingLogin();
  });

  it('keeps the user on login when required fields or credentials fail', async () => {
    await waitForTestId(screens.auth.login);
    await tapTestId('auth-submit-button');
    await waitForText('Enter a valid email address');
    await waitForText('Password must be at least 6 characters');

    await typeIntoTestId('auth-email-input', 'test@parkly.app');
    await typeIntoTestId('auth-password-input', 'wrongpass');
    await hideKeyboardIfOpen({ useNativeDismiss: true });
    await tapTestId('auth-submit-button');
    await waitForTestId('auth-error-message');
    await waitForText('Invalid credentials');
    await waitForTestId(screens.auth.login);
  });

  it('shows register form validation without leaving the register screen', async () => {
    await scrollToTestId('auth-sign-up');
    await tapTestId('auth-sign-up');
    await waitForTestId(screens.auth.register);

    await typeIntoTestId('auth-register-full-name-input', 'Test User');
    await typeIntoTestId('auth-register-email-input', 'new-user@parkly.app');
    await typeIntoTestId('auth-register-password-input', 'password1');
    await typeIntoTestId('auth-register-confirm-password-input', 'password2');
    await hideKeyboardIfOpen({ useNativeDismiss: true });
    await scrollToTestId('auth-register-submit-button');
    await tapTestId('auth-register-submit-button');

    await waitForText('Passwords do not match');
    await waitForTestId(screens.auth.register);
  });
});
