import { openDeepLink, routeWithParams } from './app';
import { tapTestId, waitForTestId } from './selectors';

const PARKING_DETAIL_ROUTE_PARAMS_BY_ID: Record<string, Record<string, string>> = {
  '1': {
    addressShort: '123 Main St, Downtown',
    distanceMeters: '278',
    latitude: '37.7761',
    longitude: '-122.4189',
    priceFrom: '5',
    ratingAvg: '4.8',
    ratingCount: '124',
    title: 'Secure Driveway near Stadium',
  },
  '4': {
    addressShort: '450 Mission St',
    distanceMeters: '112',
    latitude: '37.7732',
    longitude: '-122.4177',
    priceFrom: '8',
    ratingAvg: '4.6',
    ratingCount: '17',
    title: 'Mission Garage',
  },
};

type OpenParkingDetailViaExploreSearchOptions = {
  parkingId: string;
  searchText: string;
};

export function parkingDetailRoute(parkingId: string) {
  return routeWithParams(
    `/parking/${parkingId}`,
    PARKING_DETAIL_ROUTE_PARAMS_BY_ID[parkingId] ?? {},
  );
}

export async function openParkingDetailViaExploreSearch({
  parkingId,
  searchText,
}: OpenParkingDetailViaExploreSearchOptions) {
  await openDeepLink(
    routeWithParams('/explore', {
      mode: 'list',
      query: searchText,
    }),
  );
  await waitForTestId('explore-screen', { timeout: 30000 });
  await waitForTestId(`explore-list-card-${parkingId}`, { timeout: 30000 });
  await tapTestId(`explore-list-card-${parkingId}`, { timeout: 30000 });
  await waitForTestId('parking-detail-title', { timeout: 30000 });
}
