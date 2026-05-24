import {
  dismissSystemAlerts,
  openAndExpect,
  restartAppExpectingLogin,
  routeWithParams,
} from '../helpers/app';
import { loginAsAdmin, loginAsNormalUser, loginAsOwner } from '../helpers/auth';
import { openParkingDetailViaExploreSearch } from '../helpers/parking';
import {
  hideKeyboardIfOpen,
  scrollToTestId,
  tapTestId,
  typeIntoTestId,
  waitForAnyTestId,
  waitForTestId,
  waitForText,
} from '../helpers/selectors';
import {
  ADMIN_USER_ID,
  CHAT_CONVERSATION_ID,
  OWNER_PARKING_ID,
  PARKING_ID,
  screens,
} from '../screens/screen-ids';

describe('Parkly Appium UI screen coverage', () => {
  describe('auth screens', () => {
    before(async () => {
      await restartAppExpectingLogin();
    });

    it('renders login and register validation states', async () => {
      await waitForTestId(screens.auth.login);
      await waitForTestId('auth-email-input');
      await waitForTestId('auth-password-input');
      await waitForTestId('auth-submit-button');

      await scrollToTestId('auth-sign-up');
      await tapTestId('auth-sign-up');
      await waitForTestId(screens.auth.register);
      await waitForTestId('auth-register-full-name-input');
      await waitForTestId('auth-register-email-input');
      await waitForTestId('auth-register-password-input');
      await waitForTestId('auth-register-confirm-password-input');
      await tapTestId('auth-register-submit-button');
      await waitForText('Full name must be at least 2 characters');

      await scrollToTestId('auth-go-login');
      await tapTestId('auth-go-login');
      try {
        await waitForAnyTestId([screens.auth.login, 'auth-email-input'], { timeout: 5000 });
      } catch {
        await openAndExpect('/login', screens.auth.login);
      }
    });
  });

  describe('normal user screens', () => {
    before(async () => {
      await restartAppExpectingLogin();
      await loginAsNormalUser();
      await dismissSystemAlerts();
    });

    it('renders explore and parking discovery screens', async () => {
      await openAndExpect(routeWithParams('/explore', { mode: 'list' }), 'explore-list-mode');
      await typeIntoTestId('explore-search-input', 'Mission');
      await hideKeyboardIfOpen({ useNativeDismiss: true });
      await waitForTestId('explore-list-card-4');

      await openParkingDetailViaExploreSearch({ parkingId: PARKING_ID, searchText: 'Secure' });
      await waitForTestId('parking-detail-title');
      await waitForTestId('parking-detail-book-button');

      await openAndExpect(`/parking/reviews/${PARKING_ID}`, screens.parking.reviews);
      await waitForTestId('parking-reviews-rating-dashboard');

      await openAndExpect(
        routeWithParams(`/parking/reviews/leave/${PARKING_ID}`, {
          bookingId: 'past-1',
          title: 'Secure Driveway near Stadium',
        }),
        'leave-review-submit-button',
      );
      await waitForTestId('leave-review-star-5');
      await scrollToTestId('leave-review-text-input');
    });

    it('renders booking screens and the booking completion route', async () => {
      await openAndExpect(
        routeWithParams('/booking/book-now', {
          addressShort: '123 Main St, Downtown',
          latitude: '37.7761',
          longitude: '-122.4189',
          parkingId: PARKING_ID,
          priceFrom: '5',
          title: 'Secure Driveway near Stadium',
        }),
        screens.booking.bookNow,
      );
      await waitForTestId('book-now-start-time-button');
      await waitForTestId('book-now-end-time-button');
      await waitForTestId('book-now-confirm-button');

      await openAndExpect(
        routeWithParams('/booking/finish', {
          addressShort: '123 Main St, Downtown',
          bookingId: 'active-1',
          dateLabel: 'Today',
          latitude: '37.7761',
          longitude: '-122.4189',
          parkingId: PARKING_ID,
          timeRange: '10:00 AM - 12:00 PM',
          title: 'Secure Driveway near Stadium',
        }),
        screens.booking.finish,
      );
      await waitForTestId('finish-booking-summary-card');
      await waitForTestId('finish-booking-details-button');

      await openAndExpect('/booking/active-1', screens.booking.details);
      await waitForTestId('booking-details-scroll');

      await openAndExpect('/bookings', screens.tabs.bookings);
      await waitForAnyTestId(['bookings-upcoming-list', 'bookings-past-list', 'bookings-error']);
    });

    it('renders inbox, chat, and call screens', async () => {
      await openAndExpect('/inbox', screens.tabs.inbox);
      await waitForTestId(`inbox-thread-${CHAT_CONVERSATION_ID}`);

      await openAndExpect(`/chat/${CHAT_CONVERSATION_ID}`, screens.chat.screen);
      await waitForTestId(screens.chat.input);
      await typeIntoTestId(screens.chat.input, 'Appium smoke message');
      await tapTestId(screens.chat.send);
      await waitForText('Appium smoke message');

      await openAndExpect(`/call/${CHAT_CONVERSATION_ID}`, screens.call.screen);
      await waitForTestId(screens.call.title);
      await waitForAnyTestId(['call-cancel-button', 'call-mute-button', 'call-unavailable-state'], {
        timeout: 30000,
      });
    });

    it('renders profile, settings, appearance, and modal routes', async () => {
      await openAndExpect('/profile', screens.settings.profile);
      await waitForTestId('profile-personal-info-button');
      await waitForTestId('profile-notifications-button');
      await tapTestId('profile-notifications-button');
      await waitForTestId(screens.settings.notifications);
      await waitForTestId('notification-settings-warning-card');

      await openAndExpect('/profile', screens.settings.profile);
      await scrollToTestId('profile-appearance-button');
      await tapTestId('profile-appearance-button');
      await waitForTestId('profile-appearance-apply-button');
      await tapTestId('profile-appearance-option-light');
      await tapTestId('profile-appearance-apply-button');
      await waitForTestId(screens.settings.profile);

      await openAndExpect('/personal-information', screens.settings.personalInformation);
      await waitForTestId('personal-information-firstname-input');
      await waitForTestId('personal-information-lastname-input');
      await waitForTestId('personal-information-save-button');

      await openAndExpect('/modal', screens.modal.screen);
      await waitForTestId('modal-title');
    });
  });

  describe('owner screens', () => {
    before(async () => {
      await restartAppExpectingLogin();
      await loginAsOwner();
      await dismissSystemAlerts();
      await waitForTestId(screens.tabs.ownerParkingSpots, { timeout: 30000 });
    });

    it('renders owner parking list and create-listing controls', async () => {
      await waitForTestId(screens.tabs.ownerParkingSpots);
      await waitForTestId('owner-parking-add-button');
      await waitForAnyTestId([
        'owner-parking-grid',
        'owner-parking-list',
        'owner-parking-empty-state',
      ]);
      await typeIntoTestId('owner-parking-search-input', 'Downtown');
      await hideKeyboardIfOpen({ useNativeDismiss: true });
      await waitForAnyTestId([
        'owner-parking-grid',
        'owner-parking-list',
        'owner-parking-empty-state',
      ]);

      await openAndExpect('/parking/create-listing', screens.parking.create);
      await waitForTestId('create-listing-address-input');
      await waitForTestId('create-listing-title-input');
      await scrollToTestId('create-listing-submit-button');
      await waitForTestId('create-listing-submit-button');
    });

    it('renders owner manage spot edit screens', async () => {
      await openAndExpect(`/parking/manage/${OWNER_PARKING_ID}`, screens.parking.manage);
      await waitForTestId('manage-spot-photos-button');
      await waitForTestId('manage-spot-pricing-button');
      await waitForTestId('manage-spot-rules-button');

      await openAndExpect(
        `/parking/manage/${OWNER_PARKING_ID}/photos`,
        screens.parking.editPhotosSave,
      );
      await waitForTestId('edit-photos-add-button');

      await openAndExpect(
        `/parking/manage/${OWNER_PARKING_ID}/pricing`,
        screens.parking.editPricingSave,
      );
      await waitForTestId('edit-pricing-rate-input');
      await waitForTestId('edit-pricing-duration-button');

      await openAndExpect(
        `/parking/manage/${OWNER_PARKING_ID}/rules`,
        screens.parking.editRulesSave,
      );
      await waitForTestId('edit-rules-entry-instructions-input');
      await waitForTestId('edit-rules-entry-code-input');
    });
  });

  describe('admin screens', () => {
    before(async () => {
      await restartAppExpectingLogin();
      await loginAsAdmin();
    });

    it('renders admin dashboard and admin management routes', async () => {
      await waitForTestId(screens.admin.screen, { timeout: 30000 });
      await waitForTestId('admin-stat-users');
      await waitForTestId('admin-stat-spots');
      await waitForTestId('admin-manage-parkings');
      await waitForTestId('admin-manage-users');

      await openAndExpect('/admin/manage-parkings', screens.admin.manageParkings);
      await waitForAnyTestId([
        'admin-parkings-list',
        'admin-parkings-empty',
        'admin-parkings-error',
      ]);
      await waitForTestId('admin-parkings-search-toggle');

      await openAndExpect('/admin/manage-users', screens.admin.manageUsers);
      await waitForTestId('admin-users-search');
      await waitForAnyTestId([
        `admin-user-row-${ADMIN_USER_ID}`,
        'admin-users-empty',
        'admin-users-error',
      ]);
    });
  });
});
