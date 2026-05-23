import {
  dismissSystemAlerts,
  openAndExpect,
  restartAppExpectingLogin,
  routeWithParams,
} from '../helpers/app';
import { loginAsNormalUser } from '../helpers/auth';
import { openParkingDetailViaExploreSearch } from '../helpers/parking';
import {
  hideKeyboardIfOpen,
  scrollToTestId,
  tapTestId,
  typeIntoTestId,
  waitForTestId,
  waitForText,
} from '../helpers/selectors';
import { ADMIN_PARKING_ID, PARKING_ID, PAST_BOOKING_ID, screens } from '../screens/screen-ids';

describe('Parkly Appium renter UI interactions', () => {
  beforeEach(async () => {
    await restartAppExpectingLogin();
    await loginAsNormalUser();
    await dismissSystemAlerts();
  });

  it('filters the explore list and opens a selected parking spot', async () => {
    await openParkingDetailViaExploreSearch({
      parkingId: ADMIN_PARKING_ID,
      searchText: 'Mission',
    });
    await waitForTestId('parking-detail-title');
  });

  it('exercises parking details, reviews filters, and leave-review controls', async () => {
    await openParkingDetailViaExploreSearch({ parkingId: PARKING_ID, searchText: 'Secure' });
    await waitForTestId('parking-detail-owner-section');
    await scrollToTestId('parking-detail-feature-cctv-24-7');
    await waitForTestId('parking-detail-feature-well-lit');
    await scrollToTestId('parking-detail-read-more-button');
    await tapTestId('parking-detail-read-more-button');
    await scrollToTestId('parking-detail-location-title');

    await openAndExpect(
      routeWithParams(`/parking/reviews/${PARKING_ID}`, {
        title: 'Secure Driveway near Stadium',
      }),
      screens.parking.reviews,
    );
    await waitForTestId('parking-reviews-rating-dashboard');
    await scrollToTestId('parking-reviews-filter-bar');
    await waitForTestId('parking-review-card-review-1');
    await tapTestId('parking-reviews-sort-button');
    await waitForText('Sort: Top');
    await tapTestId('parking-reviews-filter-3');
    await waitForTestId('parking-review-card-review-4');

    await openAndExpect(
      routeWithParams(`/parking/reviews/leave/${PARKING_ID}`, {
        bookingId: PAST_BOOKING_ID,
        title: 'Secure Driveway near Stadium',
      }),
      screens.parking.leaveReviewSubmit,
    );
    await tapTestId('leave-review-submit-button');
    await dismissSystemAlerts();
    await tapTestId('leave-review-star-5');
    await waitForText('Excellent');
    await tapTestId('leave-review-perk-safe');
    await scrollToTestId('leave-review-text-input');
    await typeIntoTestId('leave-review-text-input', 'Smooth parking experience from Appium.');
    await hideKeyboardIfOpen();
  });
});
