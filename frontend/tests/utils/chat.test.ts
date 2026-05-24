import {
  formatDateSeparator,
  formatInboxTimestamp,
  formatMessageTimestamp,
  getChatAvatarColor,
  getInitials,
  getShortDisplayName,
} from '@/utils/chat';

describe('chat UI helpers', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    jest.setSystemTime(new Date(2026, 4, 22, 12, 0));
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('builds initials, deterministic colors, and short display names', () => {
    expect(getInitials('Ada Lovelace')).toBe('AL');
    expect(getChatAvatarColor('conversation-1')).toBe(getChatAvatarColor('conversation-1'));
    expect(getShortDisplayName('Ada')).toBe('Ada');
    expect(getShortDisplayName('Ada Byron Lovelace')).toBe('Ada L.');
  });

  it('formats inbox timestamps for today, yesterday, and older messages', () => {
    expect(formatInboxTimestamp(new Date(2026, 4, 22, 9, 5).toISOString())).toMatch(/9:05/);
    expect(formatInboxTimestamp(new Date(2026, 4, 21, 9, 5).toISOString())).toBe('Yesterday');
    expect(formatInboxTimestamp(new Date(2026, 4, 20, 9, 5).toISOString())).toBe('Wed');
  });

  it('formats message timestamps and date separators', () => {
    expect(formatMessageTimestamp(new Date(2026, 4, 22, 9, 5).toISOString())).toMatch(/9:05/);
    expect(formatDateSeparator(new Date(2026, 4, 22, 9, 5).toISOString())).toBe('TODAY');
    expect(formatDateSeparator(new Date(2026, 4, 21, 9, 5).toISOString())).toBe('YESTERDAY');
    expect(formatDateSeparator(new Date(2026, 4, 20, 9, 5).toISOString())).toContain('May');
  });
});
