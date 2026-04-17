import { logCustomEvent } from '@/services/firebase/analytics';

import type { SearchParkingSpotsParams } from './types';

function hasSearchCenter(
  params: SearchParkingSpotsParams | undefined,
): params is SearchParkingSpotsParams & { latitude: number; longitude: number } {
  return params?.latitude != null && params.longitude != null;
}

export function trackParkingSearch(
  params: SearchParkingSpotsParams | undefined,
  resultCount: number,
) {
  logCustomEvent('parking_search', {
    has_location: hasSearchCenter(params),
    radius_meters: params?.radiusMeters ?? null,
    result_count: resultCount,
  });
}

export function trackParkingSearchFailed(params: SearchParkingSpotsParams | undefined) {
  logCustomEvent('parking_search_failed', {
    has_location: hasSearchCenter(params),
    radius_meters: params?.radiusMeters ?? null,
  });
}
