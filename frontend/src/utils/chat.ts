function isSameCalendarDay(left: Date, right: Date) {
  return (
    left.getFullYear() === right.getFullYear() &&
    left.getMonth() === right.getMonth() &&
    left.getDate() === right.getDate()
  );
}

function isYesterday(date: Date, reference: Date) {
  const previousDay = new Date(reference);
  previousDay.setDate(reference.getDate() - 1);
  return isSameCalendarDay(date, previousDay);
}

const CHAT_AVATAR_COLORS = ['#e7b8a0', '#e9c888', '#f0c9a2', '#d9e1ec', '#b9d7f1', '#c9dfb1'];

export function getInitials(name: string) {
  return name
    .split(' ')
    .map((part) => part[0])
    .join('')
    .slice(0, 2)
    .toUpperCase();
}

export function getChatAvatarColor(seed: string) {
  let hash = 0;
  for (let index = 0; index < seed.length; index += 1) {
    hash = (hash << 5) - hash + seed.charCodeAt(index);
    hash |= 0;
  }

  return CHAT_AVATAR_COLORS[Math.abs(hash) % CHAT_AVATAR_COLORS.length];
}

export function getShortDisplayName(name: string) {
  const parts = name
    .split(' ')
    .map((part) => part.trim())
    .filter(Boolean);

  if (parts.length <= 1) {
    return name;
  }

  const lastPart = parts[parts.length - 1];
  return `${parts[0]} ${lastPart[0]}.`;
}

export function formatInboxTimestamp(isoTimestamp: string) {
  const date = new Date(isoTimestamp);
  const now = new Date();

  if (isSameCalendarDay(date, now)) {
    return date.toLocaleTimeString([], {
      hour: 'numeric',
      minute: '2-digit',
    });
  }

  if (isYesterday(date, now)) {
    return 'Yesterday';
  }

  return date.toLocaleDateString([], { weekday: 'short' });
}

export function formatMessageTimestamp(isoTimestamp: string) {
  return new Date(isoTimestamp).toLocaleTimeString([], {
    hour: 'numeric',
    minute: '2-digit',
  });
}

export function formatDateSeparator(isoTimestamp: string) {
  const date = new Date(isoTimestamp);
  const now = new Date();

  if (isSameCalendarDay(date, now)) {
    return 'TODAY';
  }

  if (isYesterday(date, now)) {
    return 'YESTERDAY';
  }

  return date.toLocaleDateString([], {
    day: 'numeric',
    month: 'short',
  });
}
