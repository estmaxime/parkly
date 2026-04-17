jest.mock('expo-font', () => ({
  isLoaded: () => true,
  loadAsync: jest.fn(() => Promise.resolve()),
  renderToImageAsync: jest.fn(async () => ({ uri: '', width: 1, height: 1 })),
}));
