import { CANCELLED_STATUSES, MUTED_TEXT } from '@/constants/booking-details';
import { PRIMARY_ACTION } from '@/constants/bookings';
import { type BookingDetails, type BookingStatus } from '@/services/bookings';
import { type EffectiveStatus, type TimerDisplay } from '@/types/booking-details';
import { formatCountdown } from '@/utils/bookings';

export function normalizeStatus(status: BookingStatus): string {
  return status.trim().toLowerCase();
}

export function titleCaseStatus(status: string): string {
  return status
    .replace(/[_-]+/g, ' ')
    .split(' ')
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ');
}

export function getEffectiveStatus(booking: BookingDetails, nowMs: number): EffectiveStatus {
  const status = normalizeStatus(booking.status);
  const startMs = new Date(booking.startTime).getTime();
  const endMs = new Date(booking.endTime).getTime();

  if (status === 'rejected') return 'rejected';
  if (CANCELLED_STATUSES.has(status)) return 'cancelled';
  if (status === 'completed') return 'completed';
  if (status === 'pending') return 'pending';

  if (status === 'active') {
    if (Number.isFinite(endMs) && endMs < nowMs) return 'completed';
    if (Number.isFinite(startMs) && startMs > nowMs) return 'confirmed';
    return 'active';
  }

  return 'unknown';
}

export function getStatusMeta(booking: BookingDetails, effectiveStatus: EffectiveStatus) {
  if (effectiveStatus === 'active') {
    return {
      backgroundColor: 'rgba(56, 255, 20, 0.1)',
      borderColor: 'rgba(56, 255, 20, 0.38)',
      color: PRIMARY_ACTION,
      icon: 'circle' as const,
      label: 'Active',
    };
  }

  if (effectiveStatus === 'confirmed') {
    return {
      backgroundColor: 'rgba(56, 255, 20, 0.1)',
      borderColor: 'rgba(56, 255, 20, 0.28)',
      color: PRIMARY_ACTION,
      icon: 'check-circle' as const,
      label: 'Confirmed',
    };
  }

  if (effectiveStatus === 'pending') {
    return {
      backgroundColor: 'rgba(234, 179, 8, 0.14)',
      borderColor: 'rgba(234, 179, 8, 0.36)',
      color: '#EAB308',
      icon: 'clock' as const,
      label: 'Pending',
    };
  }

  if (effectiveStatus === 'completed') {
    return {
      backgroundColor: 'rgba(255, 255, 255, 0.08)',
      borderColor: 'rgba(255, 255, 255, 0.12)',
      color: MUTED_TEXT,
      icon: 'check-circle' as const,
      label: 'Completed',
    };
  }

  if (effectiveStatus === 'cancelled') {
    return {
      backgroundColor: 'rgba(255, 48, 48, 0.12)',
      borderColor: 'rgba(255, 48, 48, 0.34)',
      color: '#FF3030',
      icon: 'x-circle' as const,
      label: 'Canceled',
    };
  }

  if (effectiveStatus === 'rejected') {
    return {
      backgroundColor: 'rgba(255, 69, 58, 0.12)',
      borderColor: 'rgba(255, 69, 58, 0.34)',
      color: '#FF453A',
      icon: 'x-circle' as const,
      label: 'Rejected',
    };
  }

  const rawStatus = normalizeStatus(booking.status);
  return {
    backgroundColor: 'rgba(255, 255, 255, 0.08)',
    borderColor: 'rgba(255, 255, 255, 0.12)',
    color: MUTED_TEXT,
    icon: 'alert-circle' as const,
    label: rawStatus ? titleCaseStatus(rawStatus) : 'Unknown',
  };
}

export function secondsUntilTime(targetMs: number, nowMs: number): number {
  return Math.max(0, Math.floor((targetMs - nowMs) / 1000));
}

export function formatBookingDateTime(isoString: string): string {
  const date = new Date(isoString);
  if (!Number.isFinite(date.getTime())) {
    return 'Unavailable';
  }

  return date.toLocaleString('en-US', {
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  });
}

export function formatBookingWindow(startIso: string, endIso: string): string {
  return `${formatBookingDateTime(startIso)} - ${formatBookingDateTime(endIso)}`;
}

export function getTimerDisplay(
  booking: BookingDetails,
  effectiveStatus: EffectiveStatus,
  nowMs: number,
): TimerDisplay {
  const startMs = new Date(booking.startTime).getTime();
  const endMs = new Date(booking.endTime).getTime();

  if (effectiveStatus === 'active' && Number.isFinite(endMs)) {
    return {
      isCountdown: true,
      label: 'Remaining Time',
      value: formatCountdown(secondsUntilTime(endMs, nowMs)),
    };
  }

  if (
    (effectiveStatus === 'confirmed' || effectiveStatus === 'pending') &&
    Number.isFinite(startMs) &&
    startMs > nowMs
  ) {
    return {
      isCountdown: true,
      label: effectiveStatus === 'pending' ? 'Awaiting Approval' : 'Starts In',
      value: formatCountdown(secondsUntilTime(startMs, nowMs)),
    };
  }

  if (effectiveStatus === 'pending') {
    return {
      isCountdown: false,
      label: 'Awaiting Approval',
      value: 'Pending',
    };
  }

  if (effectiveStatus === 'completed') {
    return {
      isCountdown: false,
      label: 'Completed Booking',
      value: formatBookingDateTime(booking.endTime),
    };
  }

  if (effectiveStatus === 'cancelled') {
    return {
      isCountdown: false,
      label: 'Canceled Booking',
      value: formatBookingDateTime(booking.startTime),
    };
  }

  if (effectiveStatus === 'rejected') {
    return {
      isCountdown: false,
      label: 'Rejected Booking',
      value: formatBookingDateTime(booking.startTime),
    };
  }

  return {
    isCountdown: false,
    label: 'Booking Window',
    value: formatBookingDateTime(booking.startTime),
  };
}

export function hasParkingCoordinate(
  booking: BookingDetails,
): booking is BookingDetails & { latitude: number; longitude: number } {
  return (
    typeof booking.latitude === 'number' &&
    Number.isFinite(booking.latitude) &&
    booking.latitude >= -90 &&
    booking.latitude <= 90 &&
    typeof booking.longitude === 'number' &&
    Number.isFinite(booking.longitude) &&
    booking.longitude >= -180 &&
    booking.longitude <= 180
  );
}

export function getAccessCopy(booking: BookingDetails, effectiveStatus: EffectiveStatus) {
  if (effectiveStatus === 'active') {
    return {
      code: booking.entryCode.trim() || '----',
      description: booking.accessInstructions,
      title: 'Park in assigned space',
    };
  }

  if (effectiveStatus === 'pending' || effectiveStatus === 'confirmed') {
    return {
      code: '----',
      description: 'Access details unlock once the booking is active.',
      title: effectiveStatus === 'pending' ? 'Pending approval' : 'Confirmed booking',
    };
  }

  if (effectiveStatus === 'completed') {
    return {
      code: '----',
      description: 'This booking has ended, so access details are no longer active.',
      title: 'Booking completed',
    };
  }

  if (effectiveStatus === 'cancelled') {
    return {
      code: '----',
      description: 'This booking was canceled, so access details are unavailable.',
      title: 'Booking canceled',
    };
  }

  if (effectiveStatus === 'rejected') {
    return {
      code: '----',
      description: 'This booking was rejected by the owner, so access details are unavailable.',
      title: 'Booking rejected',
    };
  }

  return {
    code: booking.entryCode.trim() || '----',
    description: booking.accessInstructions,
    title: 'Booking details',
  };
}

export function getPrimaryAction(booking: BookingDetails, effectiveStatus: EffectiveStatus) {
  if (effectiveStatus === 'active') {
    return {
      label: 'End Booking',
      confirmTitle: 'End booking?',
      confirmMessage: 'This marks the booking as completed.',
      mode: 'complete' as const,
    };
  }

  if (effectiveStatus === 'pending' || effectiveStatus === 'confirmed') {
    return {
      label: 'Cancel Booking',
      confirmTitle: 'Cancel booking?',
      confirmMessage: 'This cancels your booking request.',
      mode: 'cancel' as const,
    };
  }

  if (effectiveStatus === 'completed' && !booking.hasUserReview) {
    return {
      label: 'Leave a Review',
      mode: 'review' as const,
    };
  }

  return null;
}
