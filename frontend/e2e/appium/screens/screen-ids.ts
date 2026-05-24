export const ACTIVE_BOOKING_ID = 'active-1';
export const ADMIN_PARKING_ID = '4';
export const ADMIN_USER_ID = 'user-alice';
export const ADMIN_OWNER_USER_ID = 'user-ethan';
export const CHAT_CONVERSATION_ID = '8a2f7f22-ff7b-47ea-8bf0-741f0e4db111';
export const OWNER_BOOKING_ID = 'owner-booking-1';
export const OWNER_CONFIRMED_BOOKING_ID = 'owner-booking-3';
export const OWNER_PAST_BOOKING_ID = 'owner-booking-4';
export const OWNER_PARKING_ID = 'owner-1';
export const PARKING_ID = '1';
export const PAST_BOOKING_ID = 'past-1';
export const UPCOMING_BOOKING_ID = 'upcoming-1';

export const screens = {
  admin: {
    manageParkings: 'admin-manage-parkings-screen',
    manageUsers: 'admin-manage-users-screen',
    screen: 'admin-screen',
  },
  auth: {
    login: 'auth-login-screen',
    register: 'auth-register-screen',
  },
  booking: {
    bookNow: 'book-now-screen',
    details: 'booking-details-screen',
    finish: 'finish-booking-screen',
  },
  call: {
    screen: 'call-screen',
    title: 'call-screen-title',
  },
  chat: {
    input: 'chat-message-input',
    screen: 'chat-screen',
    send: 'chat-send-button',
  },
  modal: {
    screen: 'modal-screen',
  },
  parking: {
    create: 'create-listing-screen',
    detail: 'parking-detail-screen',
    editPhotosSave: 'edit-photos-save-button',
    editPricingSave: 'edit-pricing-save-button',
    editRulesSave: 'edit-rules-save-button',
    leaveReviewSubmit: 'leave-review-submit-button',
    manage: 'manage-spot-screen',
    reviews: 'parking-reviews-rating-dashboard',
  },
  settings: {
    notifications: 'notification-settings-screen',
    personalInformation: 'personal-information-screen',
    profile: 'profile-screen',
  },
  tabs: {
    bookings: 'bookings-screen',
    explore: 'explore-screen',
    inbox: 'inbox-screen',
    ownerParkingSpots: 'owner-parking-spots-screen',
    profile: 'profile-screen',
  },
} as const;
