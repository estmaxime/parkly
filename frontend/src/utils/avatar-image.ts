export type AvatarImageInput = {
  fileName?: string | null;
  mimeType?: string | null;
  name?: string | null;
  type?: string | null;
  uri: string;
};

export type PendingAvatar = {
  name: string;
  type: string;
  uri: string;
};

export function inferImageType(input: AvatarImageInput): string {
  const explicitType = input.type ?? input.mimeType;
  if (explicitType?.trim()) {
    return explicitType;
  }

  const lowerUri = input.uri.toLowerCase();
  if (lowerUri.endsWith('.png')) return 'image/png';
  if (lowerUri.endsWith('.webp')) return 'image/webp';
  return 'image/jpeg';
}

export function inferImageName(input: AvatarImageInput): string {
  const explicitName = input.name ?? input.fileName;
  if (explicitName?.trim()) {
    return explicitName;
  }

  const uriName = input.uri.split('/').pop()?.split('?')[0];
  if (uriName?.includes('.')) {
    return uriName;
  }

  const type = inferImageType(input);
  const extension = type === 'image/png' ? 'png' : type === 'image/webp' ? 'webp' : 'jpg';
  return `avatar.${extension}`;
}

export function buildPendingAvatar(input: AvatarImageInput): PendingAvatar {
  return {
    uri: input.uri,
    name: inferImageName(input),
    type: inferImageType(input),
  };
}
