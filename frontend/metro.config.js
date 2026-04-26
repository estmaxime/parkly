const { getDefaultConfig } = require('expo/metro-config');
const { withNativeWind } = require('nativewind/metro');

const config = getDefaultConfig(__dirname);

// react-native-reanimated re-exports its jest utilities (setUpTests,
// withReanimatedTimer, etc.) from the main index, pulling jestUtils.js into
// the production bundle and causing Hermes warnings about the undeclared
// `jest` global.  Redirect that import to an empty module so test-only code
// never ships to production.
const originalResolveRequest = config.resolver?.resolveRequest;
config.resolver = {
  ...config.resolver,
  resolveRequest: (context, moduleName, platform) => {
    if (
      context.originModulePath.includes('react-native-reanimated') &&
      moduleName === './jestUtils'
    ) {
      return { type: 'empty' };
    }
    if (originalResolveRequest) {
      return originalResolveRequest(context, moduleName, platform);
    }
    return context.resolveRequest(context, moduleName, platform);
  },
};

module.exports = withNativeWind(config, { input: './src/global.css' });
