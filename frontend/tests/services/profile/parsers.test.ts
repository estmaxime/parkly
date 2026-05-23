import {
  parseDownloadUrl,
  parseProfileNamePreviewPayload,
  parseProfileUserPayload,
} from '@/services/profile/parsers';

describe('profile response parsers', () => {
  it('parses profile users from attached user payloads', () => {
    expect(
      parseProfileUserPayload({
        attached: {
          user: {
            id: 'user-1',
            email: 'owner@parkly.test',
            firstname: 'Alex',
            lastname: 'Rivera',
            role: 'parking_owner',
            photoID: 'photo-1',
            inserted_at: '2026-05-13T10:00:00Z',
          },
        },
      }),
    ).toEqual({
      id: 'user-1',
      email: 'owner@parkly.test',
      firstname: 'Alex',
      lastname: 'Rivera',
      role: 'parking_owner',
      photoId: 'photo-1',
      avatarUrl: null,
      createdAt: '2026-05-13T10:00:00Z',
    });
  });

  it('parses profile users from attached records without a nested user', () => {
    expect(
      parseProfileUserPayload({
        attached: {
          ID: 'user-2',
          Email: 'admin@parkly.test',
          Firstname: 'Sam',
          Lastname: 'Admin',
          Role: 'admin',
          photoId: 'photo-2',
          createdAt: '2026-05-14T10:00:00Z',
        },
      }),
    ).toMatchObject({
      id: 'user-2',
      email: 'admin@parkly.test',
      firstname: 'Sam',
      lastname: 'Admin',
      role: 'admin',
      photoId: 'photo-2',
      createdAt: '2026-05-14T10:00:00Z',
    });
  });

  it('parses profile users from root user payloads', () => {
    expect(
      parseProfileUserPayload({
        user: {
          id: 'user-3',
          email: 'renter@parkly.test',
          first_name: 'Riley',
          last_name: 'Stone',
          role: 'normal_user',
          photo_id: 'photo-3',
          insertedAt: '2026-05-15T10:00:00Z',
        },
      }),
    ).toMatchObject({
      id: 'user-3',
      firstname: 'Riley',
      lastname: 'Stone',
      role: 'normal_user',
      photoId: 'photo-3',
      createdAt: '2026-05-15T10:00:00Z',
    });
  });

  it('parses direct profile users and falls back for missing optional strings', () => {
    expect(
      parseProfileUserPayload({
        id: 'user-4',
        email: 123,
        role: 'unexpected-role',
      }),
    ).toEqual({
      id: 'user-4',
      email: '',
      firstname: '',
      lastname: '',
      role: 'normal_user',
      photoId: null,
      avatarUrl: null,
      createdAt: null,
    });
  });

  it('uses later string field aliases when earlier values are blank or non-strings', () => {
    expect(
      parseProfileUserPayload({
        id: '   ',
        ID: 'user-5',
        firstname: '   ',
        first_name: 'Taylor',
        lastname: 42,
        Lastname: 'Quinn',
        email: null,
        Email: 'alias@parkly.test',
      }),
    ).toMatchObject({
      id: 'user-5',
      email: 'alias@parkly.test',
      firstname: 'Taylor',
      lastname: 'Quinn',
    });
  });

  it('throws when profile user payloads do not contain a valid record id', () => {
    expect(() => parseProfileUserPayload(null)).toThrow(
      'Profile endpoint returned no valid record',
    );
    expect(() => parseProfileUserPayload('not-a-record')).toThrow(
      'Profile endpoint returned no valid record',
    );
    expect(() => parseProfileUserPayload({ attached: { firstname: 'No Id' } })).toThrow(
      'Profile endpoint returned no valid record',
    );
  });

  it('parses profile name previews from supported payload shapes', () => {
    expect(
      parseProfileNamePreviewPayload({
        attached: {
          user: {
            id: 'preview-1',
            first_name: 'Morgan',
            last_name: 'Lee',
          },
        },
      }),
    ).toEqual({
      id: 'preview-1',
      firstname: 'Morgan',
      lastname: 'Lee',
    });

    expect(
      parseProfileNamePreviewPayload({
        attached: {
          id: 'preview-2',
          firstname: 'Casey',
          lastname: 'Hill',
        },
      }),
    ).toEqual({
      id: 'preview-2',
      firstname: 'Casey',
      lastname: 'Hill',
    });

    expect(
      parseProfileNamePreviewPayload({
        user: {
          ID: 'preview-3',
          Firstname: 'Jamie',
          Lastname: 'Fox',
        },
      }),
    ).toEqual({
      id: 'preview-3',
      firstname: 'Jamie',
      lastname: 'Fox',
    });

    expect(parseProfileNamePreviewPayload({ id: 'preview-4' })).toEqual({
      id: 'preview-4',
      firstname: '',
      lastname: '',
    });
  });

  it('throws when profile name preview payloads do not contain a valid record id', () => {
    expect(() => parseProfileNamePreviewPayload(null)).toThrow(
      'Profile endpoint returned no valid record',
    );
    expect(() => parseProfileNamePreviewPayload({ attached: { firstname: 'No Id' } })).toThrow(
      'Profile endpoint returned no valid record',
    );
  });

  it('parses avatar download URLs from backend aliases', () => {
    expect(parseDownloadUrl({ attached: { download_url: 'https://cdn.test/snake.png' } })).toBe(
      'https://cdn.test/snake.png',
    );
    expect(parseDownloadUrl({ downloadUrl: 'https://cdn.test/camel.png' })).toBe(
      'https://cdn.test/camel.png',
    );
    expect(parseDownloadUrl({ attached: 'invalid', url: 'https://cdn.test/root.png' })).toBe(
      'https://cdn.test/root.png',
    );
  });

  it('returns an empty download URL for unsupported payloads', () => {
    expect(parseDownloadUrl(null)).toBe('');
    expect(parseDownloadUrl('not-a-record')).toBe('');
    expect(parseDownloadUrl({ attached: { download_url: 123, downloadUrl: 456, url: 789 } })).toBe(
      '',
    );
  });
});
