export type BookingDetailsRouteParams = {
  bookingId?: string | string[];
  id?: string | string[];
};

export type EffectiveStatus =
  | 'active'
  | 'confirmed'
  | 'pending'
  | 'completed'
  | 'cancelled'
  | 'rejected'
  | 'unknown';

export type TimerDisplay = {
  isCountdown: boolean;
  label: string;
  value: string;
};
