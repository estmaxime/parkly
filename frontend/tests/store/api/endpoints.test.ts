import { configureStore } from '@reduxjs/toolkit';

import { adminApi } from '@/store/api/admin-api';
import {
  authApi,
  buildLoginRequestBody,
  buildLogoutRequestBody,
  buildRefreshRequestBody,
  buildRegisterRequestBody,
} from '@/store/api/auth-api';
import { baseApi } from '@/store/api/base-api';
import { bookingApi, type RawBackendBooking } from '@/store/api/booking-api';
import {
  buildCreateParkingListingRequestBody,
  buildCreateReviewRequestBody,
  buildParkingPhotoFormData,
  buildParkingPhotosFormData,
  buildParkingSearchRequestParams,
  buildReorderParkingPhotosRequestBody,
  buildUpdateOwnerParkingPricingRequestBody,
  buildUpdateOwnerParkingRulesRequestBody,
  buildUpdateParkingPhotoMetadataRequestBody,
  parkingApi,
  parseCreateParkingListingResponse,
} from '@/store/api/parking-api';
import { paymentApi } from '@/store/api/payment-api';
import { profileApi } from '@/store/api/profile-api';

jest.mock('@/config/env', () => ({
  config: {
    EXPO_PUBLIC_API_URL: 'http://localhost:8080',
  },
}));

const AUTH_USER = {
  email: 'user@parkly.app',
  firstname: 'Test',
  id: 'user-1',
  lastname: 'User',
  role: 'normal_user' as const,
};

const RAW_BOOKING: RawBackendBooking = {
  created_at: '2026-05-01T10:00:00.000Z',
  end_time: '2026-05-03T12:00:00.000Z',
  id: 'booking-1',
  parking_id: 'parking-1',
  status: 'pending',
  start_time: '2026-05-03T10:00:00.000Z',
  total_price: 20,
  updated_at: '2026-05-01T10:00:00.000Z',
  user_id: 'user-1',
};

const RAW_PARKING = {
  address: '123 Market St, San Francisco',
  call_before_arrival_minutes: 15,
  daily_rate: 96,
  description: 'Secure downtown garage',
  distance_meters: 120,
  entry_code: '1234',
  entry_instructions: 'Use the east gate',
  hourly_rate: 8,
  id: 'parking-1',
  latitude: 37.77,
  longitude: -122.42,
  max_vehicle_size: 'suv',
  minimum_booking_duration_hours: 2,
  no_overnight_parking: true,
  overnight_removal_time: '22:00',
  owner: {
    id: 'owner-1',
    name: 'Owner One',
  },
  photos: [{ is_cover: true, photo_id: 'photo-1', sort_order: 1, url: 'https://cdn/photo.jpg' }],
  rating_avg: 4.8,
  rating_count: 12,
  requires_call_before_arrival: true,
  requires_entry_code: true,
  title: 'Market Garage',
  total_bookings: 3,
};

function makeStore() {
  return configureStore({
    middleware: (getDefaultMiddleware) => getDefaultMiddleware().concat(baseApi.middleware),
    reducer: {
      [baseApi.reducerPath]: baseApi.reducer,
      auth: () => ({
        accessToken: 'access-token',
        refreshToken: 'refresh-token',
        user: AUTH_USER,
      }),
    },
  });
}

function jsonResponse(payload: unknown, status = 200): Response {
  return new Response(JSON.stringify(payload), {
    headers: { 'Content-Type': 'application/json' },
    status,
  });
}

function fetchUrl(input: RequestInfo | URL): URL {
  const rawUrl =
    typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
  return new URL(rawUrl);
}

async function fetchJsonBody(input: RequestInfo | URL): Promise<unknown> {
  if (typeof input === 'string' || input instanceof URL) {
    return null;
  }

  return input.clone().json();
}

function mockEndpointFetch(): jest.MockedFunction<typeof fetch> {
  return jest.fn(async (input, init) => {
    const request = fetchUrl(input);
    const path = request.pathname;
    const method =
      typeof input === 'string' || input instanceof URL
        ? (init?.method ?? 'GET')
        : (input.method ?? 'GET');

    if (path === '/api/auth/register') {
      return jsonResponse({
        attached: {
          access_token: 'signup-access',
          refresh_token: 'signup-refresh',
          user_id: 'signup-user',
          role: 'normal_user',
        },
      });
    }
    if (path === '/api/auth/login') {
      return jsonResponse({
        attached: {
          access_token: 'signin-access',
          refresh_token: 'signin-refresh',
          user_id: 'signin-user',
          role: 'normal_user',
        },
      });
    }
    if (path === '/api/auth/refresh') {
      return jsonResponse({
        attached: {
          access_token: 'refresh-access',
          refresh_token: 'refresh-refresh',
          user: AUTH_USER,
        },
      });
    }
    if (path === '/api/auth/logout') {
      return jsonResponse({});
    }

    if (path === '/api/admin/users/count') {
      return jsonResponse({ attached: { user_count: '7' } });
    }
    if (path === '/api/admin/users/user-1') {
      return jsonResponse({});
    }
    if (path === '/api/admin/users') {
      return jsonResponse({ attached: { users: [AUTH_USER] } });
    }
    if (path === '/api/admin/parkings/count') {
      return jsonResponse({ attached: { parking_count: '5' } });
    }
    if (path === '/api/admin/parkings/parking-1') {
      return jsonResponse({});
    }

    if (path === '/api/bookings/user/user-1') {
      return jsonResponse({ attached: [RAW_BOOKING] });
    }
    if (path === '/api/bookings/user/user-empty') {
      return jsonResponse({ attached: { rows: [] } });
    }
    if (path === '/api/bookings/booking-1') {
      return jsonResponse({ attached: RAW_BOOKING });
    }
    if (path === '/api/bookings/parking/parking-1') {
      return jsonResponse([RAW_BOOKING]);
    }
    if (path === '/api/bookings/parking/parking-empty') {
      return jsonResponse({ attached: { rows: [] } });
    }
    if (path === '/api/bookings' && method === 'POST') {
      return jsonResponse(RAW_BOOKING);
    }
    if (
      path === '/api/bookings/booking-1/cancel' ||
      path === '/api/bookings/booking-1/status' ||
      path === '/api/bookings/booking-1'
    ) {
      return jsonResponse({});
    }

    if (path === '/api/payments' && method === 'POST') {
      return jsonResponse({
        attached: {
          client_secret: 'secret',
          customer_id: 'customer-1',
          ephemeral_key: 'ephemeral',
          intent_id: 'intent-1',
          payment_id: 'payment-1',
        },
      });
    }
    if (path === '/api/payments/payment-1') {
      return jsonResponse({
        attached: {
          amount_cents: 1200,
          created_at: '2026-05-01T10:00:00Z',
          currency: 'EUR',
          id: 'payment-1',
          parking_id: 'parking-1',
          status: 'paid',
          stripe_payment_intent_id: 'pi_1',
          user_id: 'user-1',
        },
      });
    }

    if (path === '/api/users/user-1') {
      return jsonResponse({ attached: AUTH_USER });
    }
    if (path === '/api/users/user-1/avatar/url') {
      return jsonResponse({ attached: { downloadUrl: 'https://cdn/avatar.jpg' } });
    }
    if (path === '/api/users/avatar-snake/avatar/url') {
      return jsonResponse({ attached: { download_url: 'https://cdn/avatar-snake.jpg' } });
    }
    if (path === '/api/users/avatar-url/avatar/url') {
      return jsonResponse({ attached: { url: 'https://cdn/avatar-url.jpg' } });
    }
    if (path === '/api/users/avatar-empty/avatar/url') {
      return jsonResponse({ attached: {} });
    }
    if (path === '/api/users/avatar-invalid/avatar/url') {
      return jsonResponse(null);
    }
    if (
      path === '/api/users/user-1/name' ||
      path === '/api/users/user-1/avatar' ||
      path === '/api/users/user-1/role'
    ) {
      return jsonResponse({});
    }

    if (path === '/api/parkings' && method === 'POST') {
      return jsonResponse({ attached: { parking_id: 'created-parking' } });
    }
    if (path === '/api/parkings' && method === 'GET') {
      return jsonResponse({ attached: [RAW_PARKING] });
    }
    if (path === '/api/parkings/parking-1') {
      return jsonResponse({ attached: RAW_PARKING });
    }
    if (path === '/api/parkings/invalid-detail') {
      return jsonResponse({});
    }
    if (path === '/api/parkings/owner/parking-1' && method === 'GET') {
      return jsonResponse({ attached: RAW_PARKING });
    }
    if (path === '/api/parkings/owner/invalid-detail' && method === 'GET') {
      return jsonResponse({});
    }
    if (path === '/api/parkings/parking-1/photos' && method === 'POST') {
      return jsonResponse({ attached: { photo_id: 'photo-2', url: 'https://cdn/photo-2.jpg' } });
    }
    if (path === '/api/parkings/parking-1/photos' && method === 'PATCH') {
      return jsonResponse({});
    }
    if (path === '/api/parkings/parking-1/photos' && method === 'DELETE') {
      return jsonResponse({});
    }
    if (path === '/api/parkings/invalid-photo/photos' && method === 'POST') {
      return jsonResponse({});
    }
    if (
      path === '/api/parkings/parking-1/photos/bulk' ||
      path === '/api/parkings/parking-1/photos/order' ||
      path === '/api/parkings/owner/parking-1/pricing' ||
      path === '/api/parkings/owner/parking-1/rules' ||
      (path === '/api/parkings/owner/parking-1' && method === 'DELETE')
    ) {
      return jsonResponse({});
    }
    if (path === '/api/reviews/parking/parking-1') {
      return jsonResponse({
        attached: [
          {
            comment: 'Great spot',
            id: 'review-1',
            parking_id: 'parking-1',
            rating: 5,
            user: { id: 'user-1', name: 'Test User' },
          },
        ],
      });
    }
    if (path === '/api/reviews') {
      return jsonResponse({ attached: { review_id: 'review-created' } });
    }
    if (path === '/api/parkings/owner/full') {
      return jsonResponse({ attached: [RAW_PARKING] });
    }
    if (path === '/api/parking-photos/photo-1/url') {
      return jsonResponse('https://cdn/direct-photo.jpg');
    }
    if (path === '/api/parking-photos/photo-attached-string/url') {
      return jsonResponse({ attached: 'https://cdn/attached-photo.jpg' });
    }
    if (path === '/api/parking-photos/photo-attached-object/url') {
      return jsonResponse({ attached: { download_url: 'https://cdn/download-photo.jpg' } });
    }
    if (path === '/api/parking-photos/photo-data/url') {
      return jsonResponse({ data: { url: 'https://cdn/data-photo.jpg' } });
    }
    if (path === '/api/parking-photos/photo-result/url') {
      return jsonResponse({ result: { signedUrl: 'https://cdn/signed-photo.jpg' } });
    }
    if (path === '/api/parking-photos/photo-root/url') {
      return jsonResponse({ public_url: 'https://cdn/public-photo.jpg' });
    }
    if (path === '/api/parking-photos/photo-empty/url') {
      return jsonResponse(null);
    }

    return jsonResponse({ message: `Unhandled ${method} ${path}` }, 404);
  }) as jest.MockedFunction<typeof fetch>;
}

describe('store API endpoint definitions', () => {
  const originalFetch = global.fetch;
  let consoleErrorSpy: jest.SpyInstance;
  let store: ReturnType<typeof makeStore>;
  let mockFetch: jest.MockedFunction<typeof fetch>;

  beforeEach(() => {
    jest.useFakeTimers();
    consoleErrorSpy = jest.spyOn(console, 'error').mockImplementation(() => undefined);
    mockFetch = mockEndpointFetch();
    global.fetch = mockFetch;
    store = makeStore();
  });

  afterEach(() => {
    store.dispatch(baseApi.util.resetApiState());
    jest.runOnlyPendingTimers();
    jest.useRealTimers();
    consoleErrorSpy.mockRestore();
    global.fetch = originalFetch;
  });

  it('builds auth request bodies and executes auth endpoints', async () => {
    expect(
      buildLoginRequestBody({ email: 'user@parkly.app', password: 'secret' }, 'device-1'),
    ).toEqual({
      device_id: 'device-1',
      email: 'user@parkly.app',
      password: 'secret',
    });
    expect(
      buildRegisterRequestBody(
        {
          email: 'user@parkly.app',
          firstname: 'Test',
          lastname: 'User',
          password: 'secret',
        },
        'device-1',
      ),
    ).toEqual({
      device_id: 'device-1',
      email: 'user@parkly.app',
      firstname: 'Test',
      lastname: 'User',
      password: 'secret',
    });
    expect(buildRefreshRequestBody({ refreshToken: 'refresh-token' }, 'device-1')).toEqual({
      device_id: 'device-1',
      refresh_token: 'refresh-token',
    });
    expect(buildLogoutRequestBody('refresh-token', 'device-1')).toEqual({
      device_id: 'device-1',
      refresh_token: 'refresh-token',
    });

    await expect(
      store
        .dispatch(
          authApi.endpoints.signUp.initiate({
            device_id: 'device-1',
            email: 'signup@parkly.app',
            firstname: 'Signup',
            lastname: 'User',
            password: 'secret',
          }),
        )
        .unwrap(),
    ).resolves.toMatchObject({ accessToken: 'signup-access' });
    await expect(
      store
        .dispatch(
          authApi.endpoints.signIn.initiate({
            device_id: 'device-1',
            email: 'signin@parkly.app',
            password: 'secret',
          }),
        )
        .unwrap(),
    ).resolves.toMatchObject({ accessToken: 'signin-access' });
    await expect(
      store
        .dispatch(
          authApi.endpoints.refresh.initiate({
            device_id: 'device-1',
            refresh_token: 'refresh-token',
          }),
        )
        .unwrap(),
    ).resolves.toMatchObject({ accessToken: 'refresh-access' });
    await expect(
      store
        .dispatch(
          authApi.endpoints.signOut.initiate({
            device_id: 'device-1',
            refresh_token: 'refresh-token',
          }),
        )
        .unwrap(),
    ).resolves.toEqual({});
    mockFetch.mockResolvedValueOnce(jsonResponse({}));
    await expect(
      store
        .dispatch(
          authApi.endpoints.signIn.initiate({
            device_id: 'device-1',
            email: 'invalid@parkly.app',
            password: 'secret',
          }),
        )
        .unwrap(),
    ).rejects.toMatchObject({
      message: expect.stringContaining('invalid backend response'),
    });
  });

  it('executes admin endpoints with transformed responses', async () => {
    await expect(
      store
        .dispatch(
          adminApi.endpoints.getAdminParkingListings.initiate(
            { limit: 2, offset: 1 },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'parking-1' })]);
    await expect(
      store
        .dispatch(
          adminApi.endpoints.getAdminUsersCount.initiate(
            {
              role: 'admin',
              search: 'test',
            },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toBe(7);
    await expect(
      store
        .dispatch(
          adminApi.endpoints.getAdminUsers.initiate(
            {
              limit: 10,
              offset: 2,
              role: 'normal_user',
              search: 'test',
            },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'user-1' })]);
    await expect(
      store
        .dispatch(
          adminApi.endpoints.getAdminParkingListings.initiate(undefined, { subscribe: false }),
        )
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'parking-1' })]);
    await expect(
      store
        .dispatch(adminApi.endpoints.getAdminUsersCount.initiate(undefined, { subscribe: false }))
        .unwrap(),
    ).resolves.toBe(7);
    await expect(
      store
        .dispatch(adminApi.endpoints.getAdminUsers.initiate(undefined, { subscribe: false }))
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'user-1' })]);
    await expect(
      store
        .dispatch(adminApi.endpoints.getAdminParkingCount.initiate(undefined, { subscribe: false }))
        .unwrap(),
    ).resolves.toBe(5);
    await expect(
      store.dispatch(adminApi.endpoints.deleteAdminParkingListing.initiate('parking-1')).unwrap(),
    ).resolves.toEqual({});
    await expect(
      store
        .dispatch(
          adminApi.endpoints.deleteAdminUser.initiate({
            deleteListingsWithBookings: true,
            userId: 'user-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store.dispatch(adminApi.endpoints.deleteAdminUser.initiate({ userId: 'user-1' })).unwrap(),
    ).resolves.toBeUndefined();
  });

  it('executes booking endpoints and attached payload transforms', async () => {
    await expect(
      store
        .dispatch(
          bookingApi.endpoints.getBookingsByUserId.initiate(
            {
              limit: 5,
              offset: 1,
              userId: 'user-1',
            },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([RAW_BOOKING]);
    await expect(
      store
        .dispatch(
          bookingApi.endpoints.getBookingsByUserId.initiate(
            { userId: 'user-empty' },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([]);
    await expect(
      store
        .dispatch(bookingApi.endpoints.getBookingById.initiate('booking-1', { subscribe: false }))
        .unwrap(),
    ).resolves.toEqual(RAW_BOOKING);
    await expect(
      store
        .dispatch(
          bookingApi.endpoints.getBookingsByParkingId.initiate(
            {
              limit: 5,
              offset: 1,
              parkingId: 'parking-1',
            },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([RAW_BOOKING]);
    await expect(
      store
        .dispatch(
          bookingApi.endpoints.getBookingsByParkingId.initiate(
            {
              parkingId: 'parking-empty',
            },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([]);
    await expect(
      store.dispatch(bookingApi.endpoints.createBooking.initiate(RAW_BOOKING)).unwrap(),
    ).resolves.toEqual(RAW_BOOKING);
    await expect(
      store.dispatch(bookingApi.endpoints.cancelBooking.initiate('booking-1')).unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          bookingApi.endpoints.changeBookingStatus.initiate({
            bookingId: 'booking-1',
            status: 'active',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store.dispatch(bookingApi.endpoints.deleteBooking.initiate('booking-1')).unwrap(),
    ).resolves.toBeUndefined();
  });

  it('executes payment and profile endpoints', async () => {
    await expect(
      store
        .dispatch(
          paymentApi.endpoints.createPaymentIntent.initiate({
            amountCents: 1200,
            bookingId: 'booking-1',
            currency: 'EUR',
            parkingId: 'parking-1',
          }),
        )
        .unwrap(),
    ).resolves.toMatchObject({ paymentId: 'payment-1' });
    await expect(
      store
        .dispatch(
          paymentApi.endpoints.createPaymentIntent.initiate({
            amountCents: 500,
            currency: 'EUR',
          }),
        )
        .unwrap(),
    ).resolves.toMatchObject({ paymentId: 'payment-1' });
    await expect(
      store
        .dispatch(
          paymentApi.endpoints.getPayment.initiate(
            { paymentId: 'payment-1' },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toMatchObject({ status: 'paid' });
    await expect(
      store
        .dispatch(profileApi.endpoints.getProfile.initiate('user-1', { subscribe: false }))
        .unwrap(),
    ).resolves.toMatchObject({ id: 'user-1' });
    await expect(
      store
        .dispatch(
          profileApi.endpoints.getAvatarDownloadUrl.initiate('user-1', { subscribe: false }),
        )
        .unwrap(),
    ).resolves.toBe('https://cdn/avatar.jpg');
    await expect(
      store
        .dispatch(
          profileApi.endpoints.getAvatarDownloadUrl.initiate('avatar-snake', {
            subscribe: false,
          }),
        )
        .unwrap(),
    ).resolves.toBe('https://cdn/avatar-snake.jpg');
    await expect(
      store
        .dispatch(
          profileApi.endpoints.getAvatarDownloadUrl.initiate('avatar-url', { subscribe: false }),
        )
        .unwrap(),
    ).resolves.toBe('https://cdn/avatar-url.jpg');
    await expect(
      store
        .dispatch(
          profileApi.endpoints.getAvatarDownloadUrl.initiate('avatar-empty', {
            subscribe: false,
          }),
        )
        .unwrap(),
    ).resolves.toBe('');
    await expect(
      store
        .dispatch(
          profileApi.endpoints.getAvatarDownloadUrl.initiate('avatar-invalid', {
            subscribe: false,
          }),
        )
        .unwrap(),
    ).resolves.toBe('');
    await expect(
      store
        .dispatch(
          profileApi.endpoints.updateName.initiate({
            firstname: 'Updated',
            lastname: 'User',
            userId: 'user-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          profileApi.endpoints.updateAvatar.initiate({
            mimeType: 'image/jpeg',
            uri: 'file:///avatar.jpg',
            userId: 'user-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          profileApi.endpoints.updateRole.initiate({
            role: 'parking_owner',
            userId: 'user-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
  });

  it('builds parking request helpers', () => {
    expect(
      buildCreateParkingListingRequestBody({
        address: '123 Market St',
        callBeforeArrivalMinutes: 15,
        dailyRate: 96,
        description: '  Secure spot  ',
        entryCode: '  1234  ',
        entryInstructions: '  Use gate  ',
        hourlyRate: 8,
        latitude: 37.77,
        longitude: -122.42,
        maxVehicleSize: 'suv',
        noOvernightParking: true,
        overnightRemovalTime: '22:00:00',
        requiresCallBeforeArrival: true,
        requiresEntryCode: true,
        spotType: 'garage',
        title: 'Market Garage',
      }),
    ).toMatchObject({
      call_before_arrival_minutes: 15,
      description: 'Secure spot',
      entry_code: '1234',
      entry_instructions: 'Use gate',
      overnight_removal_time: '22:00',
    });
    expect(
      buildCreateParkingListingRequestBody({
        address: '123 Market St',
        dailyRate: 96,
        description: '   ',
        hourlyRate: 8,
        latitude: 37.77,
        longitude: -122.42,
        maxVehicleSize: 'suv',
        spotType: 'garage',
        title: 'Market Garage',
      }),
    ).toMatchObject({
      no_overnight_parking: false,
      requires_call_before_arrival: false,
      requires_entry_code: false,
    });
    expect(
      buildCreateParkingListingRequestBody({
        address: '123 Market St',
        dailyRate: 96,
        description: 'Secure spot',
        hourlyRate: 8,
        latitude: 37.77,
        longitude: -122.42,
        maxVehicleSize: 'suv',
        overnightRemovalTime: '22:15',
        spotType: 'garage',
        title: 'Market Garage',
      }),
    ).toMatchObject({
      overnight_removal_time: '22:15',
    });
    expect(buildParkingSearchRequestParams()).toBeUndefined();
    expect(buildParkingSearchRequestParams({ limit: 10 })).toEqual({
      limit: '10',
    });
    expect(
      buildParkingSearchRequestParams({
        desc: true,
        latitude: 37.77,
        limit: 10,
        longitude: -122.42,
        offset: 1,
        sortBy: 'price',
        vehicleTypes: ['compact', 'suv'],
      }),
    ).toEqual({
      desc: 'true',
      latitude: '37.77',
      limit: '10',
      longitude: '-122.42',
      offset: '1',
      radius_m: '1200',
      sort_by: 'price',
      vehicle_type: 'compact,suv',
    });
    expect(buildUpdateOwnerParkingPricingRequestBody({})).toEqual({});
    expect(
      buildUpdateOwnerParkingPricingRequestBody({
        dailyRate: 96,
        hourlyRate: 8,
        minimumBookingDurationHours: 2,
      }),
    ).toEqual({
      daily_rate: 96,
      hourly_rate: 8,
      minimum_booking_duration_hours: 2,
    });
    expect(buildUpdateOwnerParkingRulesRequestBody({})).toEqual({});
    expect(
      buildUpdateOwnerParkingRulesRequestBody({ entryCode: '  ', entryInstructions: null }),
    ).toEqual({
      entry_code: null,
      entry_instructions: null,
    });
    expect(
      buildUpdateOwnerParkingRulesRequestBody({
        callBeforeArrivalMinutes: 10,
        entryCode: '1234',
        entryInstructions: 'Use gate',
        noOvernightParking: false,
        overnightRemovalTime: '',
        requiresCallBeforeArrival: true,
        requiresEntryCode: true,
      }),
    ).toEqual({
      call_before_arrival_minutes: 10,
      entry_code: '1234',
      entry_instructions: 'Use gate',
      no_overnight_parking: false,
      overnight_removal_time: null,
      requires_call_before_arrival: true,
      requires_entry_code: true,
    });
    expect(buildUpdateParkingPhotoMetadataRequestBody({ photoId: 'photo-1' })).toEqual({
      photo_id: 'photo-1',
    });
    expect(
      buildUpdateParkingPhotoMetadataRequestBody({
        isCover: false,
        photoId: 'photo-1',
        sortOrder: 2,
      }),
    ).toEqual({
      is_cover: false,
      photo_id: 'photo-1',
      sort_order: 2,
    });
    expect(buildReorderParkingPhotosRequestBody(['photo-2', 'photo-1'])).toEqual({
      photo_ids: ['photo-2', 'photo-1'],
    });
    expect(
      buildCreateReviewRequestBody({
        accurateListing: true,
        clean: true,
        easyAccess: true,
        greatHost: true,
        parkingId: 'parking-1',
        rating: 5,
        reviewText: '  Great spot  ',
        safe: true,
      }),
    ).toMatchObject({ review_text: 'Great spot' });
    expect(
      buildCreateReviewRequestBody({
        accurateListing: true,
        clean: true,
        easyAccess: true,
        greatHost: true,
        parkingId: 'parking-1',
        rating: 5,
        reviewText: ' ',
        safe: true,
      }),
    ).not.toHaveProperty('review_text');
    expect(buildParkingPhotosFormData([{ uri: 'file:///one.jpg' }])).toBeInstanceOf(FormData);
    expect(buildParkingPhotoFormData({ uri: 'file:///one.jpg' })).toBeInstanceOf(FormData);
    expect(parseCreateParkingListingResponse(['parking-from-array'])).toEqual({
      parkingId: 'parking-from-array',
    });
    expect(parseCreateParkingListingResponse(null)).toEqual({
      parkingId: null,
    });
    expect(
      parseCreateParkingListingResponse([[null], [{ uuid: 'parking-from-nested-array' }]]),
    ).toEqual({
      parkingId: 'parking-from-nested-array',
    });
    expect(
      parseCreateParkingListingResponse({
        attached: { data: { result: { parking: { id: 'too-deep' } } } },
      }),
    ).toEqual({
      parkingId: null,
    });
    expect(
      parseCreateParkingListingResponse({ attached: { data: { uuid: 'nested-parking' } } }),
    ).toEqual({
      parkingId: 'nested-parking',
    });
  });

  it('executes parking endpoints and invalid transform branches', async () => {
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.createParkingListing.initiate({
            address: '123 Market St',
            dailyRate: 96,
            description: 'Secure spot',
            hourlyRate: 8,
            latitude: 37.77,
            longitude: -122.42,
            maxVehicleSize: 'suv',
            spotType: 'garage',
            title: 'Market Garage',
          }),
        )
        .unwrap(),
    ).resolves.toEqual({ parkingId: 'created-parking' });
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.bulkUploadParkingPhotos.initiate({
            parkingId: 'parking-1',
            photos: [{ uri: 'file:///one.jpg' }],
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.uploadParkingPhoto.initiate({
            parkingId: 'parking-1',
            photo: { uri: 'file:///one.jpg' },
          }),
        )
        .unwrap(),
    ).resolves.toMatchObject({ photoId: 'photo-2' });
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.uploadParkingPhoto.initiate({
            parkingId: 'invalid-photo',
            photo: { uri: 'file:///one.jpg' },
          }),
        )
        .unwrap(),
    ).rejects.toMatchObject({
      message: expect.stringContaining('invalid record'),
    });
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.searchParkingSpots.initiate({
            latitude: 37.77,
            longitude: -122.42,
          }),
        )
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'parking-1' })]);
    await expect(
      store.dispatch(parkingApi.endpoints.searchParkingSpots.initiate()).unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'parking-1' })]);
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.getParkingSpotDetail.initiate('parking-1', { subscribe: false }),
        )
        .unwrap(),
    ).resolves.toMatchObject({ id: 'parking-1' });
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.getParkingSpotDetail.initiate('invalid-detail', {
            subscribe: false,
          }),
        )
        .unwrap(),
    ).rejects.toMatchObject({
      message: expect.stringContaining('invalid record'),
    });
    await expect(
      store
        .dispatch(parkingApi.endpoints.getOwnerParkingSpotDetails.initiate('parking-1'))
        .unwrap(),
    ).resolves.toMatchObject({ id: 'parking-1', totalBookings: 3 });
    await expect(
      store
        .dispatch(parkingApi.endpoints.getOwnerParkingSpotDetails.initiate('invalid-detail'))
        .unwrap(),
    ).rejects.toMatchObject({
      message: expect.stringContaining('invalid record'),
    });
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.updateOwnerParkingPricing.initiate({
            input: { hourlyRate: 9 },
            parkingId: 'parking-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.updateOwnerParkingRules.initiate({
            input: { requiresEntryCode: true },
            parkingId: 'parking-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.updateParkingPhotoMetadata.initiate({
            input: { isCover: true, photoId: 'photo-1', sortOrder: 1 },
            parkingId: 'parking-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.deleteParkingPhoto.initiate({
            parkingId: 'parking-1',
            photoId: 'photo-1',
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.reorderParkingPhotos.initiate({
            parkingId: 'parking-1',
            photoIds: ['photo-2', 'photo-1'],
          }),
        )
        .unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store.dispatch(parkingApi.endpoints.deleteOwnerParkingListing.initiate('parking-1')).unwrap(),
    ).resolves.toBeUndefined();
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.getParkingReviews.initiate('parking-1', { subscribe: false }),
        )
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'review-1' })]);
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.createReview.initiate({
            accurateListing: true,
            clean: true,
            easyAccess: true,
            greatHost: true,
            parkingId: 'parking-1',
            rating: 5,
            reviewText: 'Great',
            safe: true,
          }),
        )
        .unwrap(),
    ).resolves.toEqual({ reviewId: 'review-created' });
    mockFetch.mockResolvedValueOnce(jsonResponse({ attached: { id: 'review-direct' } }));
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.createReview.initiate({
            accurateListing: true,
            clean: true,
            easyAccess: true,
            greatHost: true,
            parkingId: 'parking-1',
            rating: 5,
            safe: true,
          }),
        )
        .unwrap(),
    ).resolves.toEqual({ reviewId: 'review-direct' });
    mockFetch.mockResolvedValueOnce(jsonResponse({}));
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.createReview.initiate({
            accurateListing: true,
            clean: true,
            easyAccess: true,
            greatHost: true,
            parkingId: 'parking-1',
            rating: 5,
            safe: true,
          }),
        )
        .unwrap(),
    ).resolves.toEqual({ reviewId: null });
    mockFetch.mockResolvedValueOnce(jsonResponse(null));
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.createReview.initiate({
            accurateListing: true,
            clean: true,
            easyAccess: true,
            greatHost: true,
            parkingId: 'parking-1',
            rating: 5,
            safe: true,
          }),
        )
        .unwrap(),
    ).resolves.toEqual({ reviewId: null });
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.listOwnerParkingSpots.initiate(
            {
              ownerId: 'owner-1',
              params: { limit: 2, offset: 1 },
            },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'parking-1' })]);
    await expect(
      store
        .dispatch(
          parkingApi.endpoints.listOwnerParkingSpots.initiate(
            {
              ownerId: 'owner-1',
            },
            { subscribe: false },
          ),
        )
        .unwrap(),
    ).resolves.toEqual([expect.objectContaining({ id: 'parking-1' })]);
    await expect(
      store.dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate('photo-1')).unwrap(),
    ).resolves.toBe('https://cdn/direct-photo.jpg');
    await expect(
      store
        .dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate('photo-attached-string'))
        .unwrap(),
    ).resolves.toBe('https://cdn/attached-photo.jpg');
    await expect(
      store
        .dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate('photo-attached-object'))
        .unwrap(),
    ).resolves.toBe('https://cdn/download-photo.jpg');
    await expect(
      store
        .dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate('photo-data'))
        .unwrap(),
    ).resolves.toBe('https://cdn/data-photo.jpg');
    await expect(
      store
        .dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate('photo-result'))
        .unwrap(),
    ).resolves.toBe('https://cdn/signed-photo.jpg');
    await expect(
      store
        .dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate('photo-root'))
        .unwrap(),
    ).resolves.toBe('https://cdn/public-photo.jpg');
    await expect(
      store
        .dispatch(parkingApi.endpoints.getParkingPhotoDownloadUrl.initiate('photo-empty'))
        .unwrap(),
    ).resolves.toBe('');
  });

  it('sends expected JSON bodies for representative endpoints', async () => {
    await store.dispatch(
      adminApi.endpoints.deleteAdminUser.initiate({
        userId: 'user-1',
      }),
    );
    await store.dispatch(
      bookingApi.endpoints.changeBookingStatus.initiate({
        bookingId: 'booking-1',
        status: 'active',
      }),
    );

    const deleteUserRequest = mockFetch.mock.calls.find(([input]) =>
      fetchUrl(input).pathname.endsWith('/api/admin/users/user-1'),
    )?.[0];
    const statusRequest = mockFetch.mock.calls.find(([input]) =>
      fetchUrl(input).pathname.endsWith('/api/bookings/booking-1/status'),
    )?.[0];

    expect(
      deleteUserRequest
        ? fetchUrl(deleteUserRequest).searchParams.get('delete_listings_with_bookings')
        : null,
    ).toBe('false');
    await expect(statusRequest ? fetchJsonBody(statusRequest) : null).resolves.toEqual({
      status: 'active',
    });
  });
});
