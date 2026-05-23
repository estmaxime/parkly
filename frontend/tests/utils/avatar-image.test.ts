import { buildPendingAvatar, inferImageName, inferImageType } from '@/utils/avatar-image';

describe('avatar image helpers', () => {
  it('prefers explicit type and name metadata', () => {
    expect(
      buildPendingAvatar({
        name: 'profile.jpeg',
        type: 'image/jpeg',
        uri: 'file:///tmp/ignored.png',
      }),
    ).toEqual({
      name: 'profile.jpeg',
      type: 'image/jpeg',
      uri: 'file:///tmp/ignored.png',
    });
  });

  it('infers image types from URI extensions', () => {
    expect(inferImageType({ uri: 'file:///tmp/avatar.png' })).toBe('image/png');
    expect(inferImageType({ uri: 'file:///tmp/avatar.webp' })).toBe('image/webp');
    expect(inferImageType({ uri: 'file:///tmp/avatar' })).toBe('image/jpeg');
  });

  it('infers image names from URI paths or generated extensions', () => {
    expect(inferImageName({ uri: 'file:///tmp/avatar.png?cache=1' })).toBe('avatar.png');
    expect(inferImageName({ uri: 'file:///tmp/avatar', type: 'image/png' })).toBe('avatar.png');
    expect(inferImageName({ uri: 'file:///tmp/avatar', type: 'image/webp' })).toBe('avatar.webp');
    expect(inferImageName({ uri: 'file:///tmp/avatar', type: 'image/jpeg' })).toBe('avatar.jpg');
  });
});
