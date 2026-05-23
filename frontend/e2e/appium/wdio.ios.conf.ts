import { baseConfig, buildIosCapabilities } from './wdio.shared.conf';

export const config: WebdriverIO.Config = {
  ...baseConfig,
  capabilities: [buildIosCapabilities()],
};
