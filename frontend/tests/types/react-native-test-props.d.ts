import 'react-native';

declare module 'react-native' {
  interface ViewProps {
    dataPhotoId?: string | null;
    pressableStyle?: unknown;
    source?: unknown;
  }
}
