import { dismissSystemAlerts, openAndExpect, restartAppExpectingLogin } from '../helpers/app';
import { loginAsAdmin, loginAsOwner } from '../helpers/auth';
import {
  hideKeyboardIfOpen,
  tapTestId,
  typeIntoTestId,
  waitForTestId,
  waitForTestIdToDisappear,
} from '../helpers/selectors';
import {
  ADMIN_OWNER_USER_ID,
  ADMIN_USER_ID,
  OWNER_BOOKING_ID,
  OWNER_CONFIRMED_BOOKING_ID,
  OWNER_PARKING_ID,
  OWNER_PAST_BOOKING_ID,
  PARKING_ID,
  screens,
} from '../screens/screen-ids';

describe('Parkly Appium owner UI interactions', () => {
  before(async () => {
    await restartAppExpectingLogin();
    await loginAsOwner();
    await dismissSystemAlerts();
  });

  it('switches owner booking tabs and shows booking actions', async () => {
    await openAndExpect('/bookings', screens.tabs.bookings);
    await waitForTestId('bookings-owner-list', { timeout: 30000 });
    await waitForTestId(`bookings-owner-item-${OWNER_BOOKING_ID}`);
    await waitForTestId(`bookings-owner-reject-${OWNER_BOOKING_ID}`);
    await waitForTestId(`bookings-owner-confirm-${OWNER_BOOKING_ID}`);

    await tapTestId('bookings-owner-tab-upcoming');
    await waitForTestId(`bookings-owner-item-${OWNER_CONFIRMED_BOOKING_ID}`, { timeout: 30000 });
    await waitForTestId(`bookings-owner-message-${OWNER_CONFIRMED_BOOKING_ID}`);

    await tapTestId('bookings-owner-tab-past');
    await waitForTestId(`bookings-owner-item-${OWNER_PAST_BOOKING_ID}`, { timeout: 30000 });
  });

  it('opens and cancels the owner listing delete confirmation', async () => {
    await openAndExpect(`/parking/manage/${OWNER_PARKING_ID}`, screens.parking.manage);
    await waitForTestId('manage-spot-delete-button', { timeout: 30000 });
    await tapTestId('manage-spot-delete-button');
    await waitForTestId('delete-listing-confirm-button');
    await waitForTestId('delete-listing-cancel-button');
    await tapTestId('delete-listing-cancel-button');
    await waitForTestIdToDisappear('delete-listing-confirm-button');
    await waitForTestId(screens.parking.manage);
  });
});

describe('Parkly Appium admin UI interactions', () => {
  before(async () => {
    await restartAppExpectingLogin();
    await loginAsAdmin();
    await dismissSystemAlerts();
  });

  it('searches admin parkings and cancels the delete modal', async () => {
    await openAndExpect('/admin/manage-parkings', screens.admin.manageParkings);
    await waitForTestId('admin-parkings-list', { timeout: 30000 });
    await waitForTestId(`admin-parking-card-${PARKING_ID}`);

    await tapTestId('admin-parkings-search-toggle');
    await waitForTestId('admin-parkings-search-input');
    await typeIntoTestId('admin-parkings-search-input', 'Secure');
    await hideKeyboardIfOpen({ useNativeDismiss: true });
    await waitForTestId(`admin-parking-card-${PARKING_ID}`, { timeout: 30000 });
    await tapTestId(`admin-parking-delete-${PARKING_ID}`);
    await waitForTestId('admin-delete-parking-modal');
    await tapTestId('admin-delete-remove-related');
    await tapTestId('admin-delete-cancel');
    await waitForTestIdToDisappear('admin-delete-parking-modal');
  });

  it('filters admin users and cancels the delete user modal', async () => {
    await openAndExpect('/admin/manage-users', screens.admin.manageUsers);
    await waitForTestId('admin-users-search');
    await waitForTestId(`admin-user-row-${ADMIN_USER_ID}`, { timeout: 30000 });

    await tapTestId('admin-users-filter-owners');
    await waitForTestId('admin-user-row-user-bob', { timeout: 30000 });
    await typeIntoTestId('admin-users-search', 'Ethan');
    await hideKeyboardIfOpen();
    await waitForTestId(`admin-user-row-${ADMIN_OWNER_USER_ID}`, { timeout: 30000 });
    await tapTestId(`admin-delete-user-${ADMIN_OWNER_USER_ID}`);
    await waitForTestId('admin-delete-user-modal');
    await waitForTestId('admin-delete-user-listings-notice');
    await tapTestId('admin-delete-modal-close');
    await waitForTestIdToDisappear('admin-delete-user-modal');
  });
});
