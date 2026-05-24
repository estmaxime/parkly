import { baseConfig, buildAndroidCapabilities } from './wdio.shared.conf';

export const config: WebdriverIO.Config = {
  ...baseConfig,
  capabilities: [buildAndroidCapabilities()],
};
