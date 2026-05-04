export type CarPlayStatus =
  | 'loading'
  | 'ready'
  | 'empty'
  | 'noPermission'
  | 'noAuth'
  | 'networkError';

export interface CarPlayParkingPayload {
  id: string;
  title: string;
  addressShort: string;
  latitude: number;
  longitude: number;
  formattedDistance?: string;
  priceLabel?: string;
  availabilityLabel?: string;
}

export interface CarPlayCoordinate {
  latitude: number;
  longitude: number;
}

export interface CarPlayInitialState {
  isConnected: boolean;
}
