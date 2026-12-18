/* global __dirname */

/**
 * Expo config plugin: Apple CarPlay support.
 *
 * Runs at `expo prebuild`. Because `ios/` is gitignored and regenerated, this
 * plugin is the source of truth for the CarPlay native integration:
 *
 *   1. adds the `com.apple.developer.carplay-parking` entitlement,
 *   2. registers both the phone and CarPlay scenes in `Info.plist`,
 *   3. makes Expo's AppDelegate defer RN startup to the phone scene delegate
 *      and explicitly select the phone / CarPlay scene delegates,
 *   4. copies the Swift / Objective-C sources from `./ios/` into
 *      `ios/<projectName>/CarPlay/`,
 *   5. attaches those files to the main Xcode target so they compile.
 *
 * All steps are idempotent: re-running `expo prebuild` (with or without
 * `--clean`) leaves the project in the same correct state.
 */

const fs = require('fs');
const path = require('path');

const {
  withAppDelegate,
  withDangerousMod,
  withEntitlementsPlist,
  withInfoPlist,
  withXcodeProject,
} = require('@expo/config-plugins');

const ENTITLEMENT_KEY = 'com.apple.developer.carplay-parking';
const PHONE_SCENE_ROLE = 'UIWindowSceneSessionRoleApplication';
const CARPLAY_SCENE_ROLE = 'CPTemplateApplicationSceneSessionRoleApplication';
const CARPLAY_GROUP_NAME = 'CarPlay';
const NATIVE_FILES = [
  'PhoneSceneDelegate.swift',
  'CarPlaySceneDelegate.swift',
  'CarPlayManager.swift',
  'CarPlayParkingSpot.swift',
  'CarPlayBridge.m',
];
const APP_DELEGATE_SCENE_MARKER = 'with-carplay-scene-startup';
const APP_DELEGATE_CONFIGURATION_MARKER = 'with-carplay-scene-configuration';

function withCarPlayEntitlements(config) {
  return withEntitlementsPlist(config, (cfg) => {
    cfg.modResults[ENTITLEMENT_KEY] = true;
    return cfg;
  });
}

function withCarPlaySceneManifest(config) {
  return withInfoPlist(config, (cfg) => {
    const plist = cfg.modResults;
    const existing = plist.UIApplicationSceneManifest ?? {};
    const existingConfigs = existing.UISceneConfigurations ?? {};
    const nextConfigs = { ...existingConfigs };

    nextConfigs[PHONE_SCENE_ROLE] = [
      {
        UISceneClassName: 'UIWindowScene',
        UISceneConfigurationName: 'Default Configuration',
        UISceneDelegateClassName: '$(PRODUCT_MODULE_NAME).PhoneSceneDelegate',
      },
    ];

    nextConfigs[CARPLAY_SCENE_ROLE] = [
      {
        UISceneClassName: 'CPTemplateApplicationScene',
        UISceneConfigurationName: 'Parkly CarPlay',
        UISceneDelegateClassName: '$(PRODUCT_MODULE_NAME).CarPlaySceneDelegate',
      },
    ];

    plist.UIApplicationSceneManifest = {
      ...existing,
      UIApplicationSupportsMultipleScenes: true,
      UISceneConfigurations: nextConfigs,
    };

    return cfg;
  });
}

function withCarPlayAppDelegate(config) {
  return withAppDelegate(config, (cfg) => {
    const appDelegate = cfg.modResults;

    if (appDelegate.language !== 'swift') {
      throw new Error('with-carplay: expected Swift AppDelegate.');
    }

    // Other config plugins put their own lines inside the startup block, between
    // the window setup and startReactNative (@react-native-firebase/app inserts
    // FirebaseApp.configure() there). Those lines are captured as `hoisted` and
    // kept above the iOS 13 check, so they still run on every launch.
    const otherLines = '((?:(?!#if\\b|#endif\\b)[^\\n]*\\n)*?)';
    const generatedStartupBlockPattern = new RegExp(
      `#if os\\(iOS\\) \\|\\| os\\(tvOS\\)\\n${otherLines}    // @generated begin ${APP_DELEGATE_SCENE_MARKER} - expo config plugin[\\s\\S]*?    // @generated end ${APP_DELEGATE_SCENE_MARKER}\\n#endif`,
    );
    const originalStartupPattern = new RegExp(
      `#if os\\(iOS\\) \\|\\| os\\(tvOS\\)\\n    window = UIWindow\\(frame: UIScreen\\.main\\.bounds\\)\\n${otherLines}    factory\\.startReactNative\\(\\n      withModuleName: "main",\\n      in: window,\\n      launchOptions: launchOptions\\)\\n#endif`,
    );
    const generatedConfigurationPattern = new RegExp(
      `\\n  // @generated begin ${APP_DELEGATE_CONFIGURATION_MARKER} - expo config plugin[\\s\\S]*?  // @generated end ${APP_DELEGATE_CONFIGURATION_MARKER}\\n`,
    );

    if (
      appDelegate.contents.includes(APP_DELEGATE_SCENE_MARKER) &&
      !generatedStartupBlockPattern.test(appDelegate.contents)
    ) {
      return cfg;
    }

    const buildStartup = (hoisted) => `#if os(iOS) || os(tvOS)
${hoisted}    // @generated begin ${APP_DELEGATE_SCENE_MARKER} - expo config plugin
    if #available(iOS 13.0, *) {
      // React Native starts from PhoneSceneDelegate because CarPlay requires
      // UIApplicationSceneManifest / scene lifecycle support.
    } else {
      window = UIWindow(frame: UIScreen.main.bounds)
      factory.startReactNative(
        withModuleName: "main",
        in: window,
        launchOptions: launchOptions)
    }
    // @generated end ${APP_DELEGATE_SCENE_MARKER}
#endif`;

    const startupPattern = generatedStartupBlockPattern.test(appDelegate.contents)
      ? generatedStartupBlockPattern
      : originalStartupPattern;

    if (!startupPattern.test(appDelegate.contents)) {
      throw new Error(
        'with-carplay: could not find Expo React Native startup block in AppDelegate.',
      );
    }

    appDelegate.contents = appDelegate.contents.replace(startupPattern, (_match, hoisted) =>
      buildStartup(hoisted),
    );

    const sceneConfiguration = `
  // @generated begin ${APP_DELEGATE_CONFIGURATION_MARKER} - expo config plugin
  @objc(application:configurationForConnectingSceneSession:options:)
  public func application(
    _ application: UIApplication,
    configurationForConnecting connectingSceneSession: UISceneSession,
    options: UIScene.ConnectionOptions
  ) -> UISceneConfiguration {
    let configurationName: String
    if connectingSceneSession.role == .windowApplication {
      configurationName = "Default Configuration"
    } else {
      configurationName = "Parkly CarPlay"
    }

    let configuration = UISceneConfiguration(
      name: configurationName,
      sessionRole: connectingSceneSession.role
    )

    if connectingSceneSession.role == .windowApplication {
      configuration.delegateClass = PhoneSceneDelegate.self
    } else if connectingSceneSession.role.rawValue == "CPTemplateApplicationSceneSessionRoleApplication" {
      configuration.delegateClass = CarPlaySceneDelegate.self
    }

    return configuration
  }
  // @generated end ${APP_DELEGATE_CONFIGURATION_MARKER}
`;

    if (generatedConfigurationPattern.test(appDelegate.contents)) {
      appDelegate.contents = appDelegate.contents.replace(
        generatedConfigurationPattern,
        sceneConfiguration,
      );
      return cfg;
    }

    if (!appDelegate.contents.includes('\n  // Linking API')) {
      throw new Error(
        'with-carplay: could not find AppDelegate insertion point for scene configuration.',
      );
    }

    appDelegate.contents = appDelegate.contents.replace(
      '\n  // Linking API',
      `${sceneConfiguration}\n  // Linking API`,
    );
    return cfg;
  });
}

function withCarPlayNativeSources(config) {
  // Step 1: copy the Swift/ObjC files into ios/<projectName>/CarPlay/.
  const configWithFiles = withDangerousMod(config, [
    'ios',
    async (cfg) => {
      const { platformProjectRoot, projectName } = cfg.modRequest;
      if (!projectName) {
        throw new Error('with-carplay: missing projectName from prebuild context.');
      }

      const targetDir = path.join(platformProjectRoot, projectName, CARPLAY_GROUP_NAME);
      const sourceDir = path.join(__dirname, 'ios');

      fs.mkdirSync(targetDir, { recursive: true });

      for (const file of NATIVE_FILES) {
        const src = path.join(sourceDir, file);
        const dst = path.join(targetDir, file);
        const sourceContent = fs.readFileSync(src);
        fs.writeFileSync(dst, sourceContent);
      }

      return cfg;
    },
  ]);

  // Step 2: register the new files with the Xcode project so they're compiled.
  return withXcodeProject(configWithFiles, (cfg) => {
    const project = cfg.modResults;
    const projectName = cfg.modRequest.projectName;
    if (!projectName) {
      throw new Error('with-carplay: missing projectName from prebuild context.');
    }

    const target = project.getFirstTarget();
    const groupKey = ensureCarPlayGroup(project, projectName);

    for (const file of NATIVE_FILES) {
      if (isFileInBuildPhase(project, file)) {
        continue;
      }

      // Group's `path` is `frontend/CarPlay`, so each file's path is just the
      // basename — Xcode resolves to `ios/frontend/CarPlay/<file>`.
      project.addSourceFile(file, { target: target.uuid }, groupKey);
    }

    return cfg;
  });
}

function ensureCarPlayGroup(project, projectName) {
  const existingKey = findGroupKeyByName(project, CARPLAY_GROUP_NAME);
  if (existingKey) {
    return existingKey;
  }

  // Group's path matches its on-disk location (`ios/frontend/CarPlay/`).
  // Files added inside use bare basenames and Xcode resolves them against
  // this path. A previous attempt to use a logical group (`path = null`)
  // ended up writing the literal string `"null"` into the pbxproj.
  const groupPath = `${projectName}/${CARPLAY_GROUP_NAME}`;
  const newGroup = project.addPbxGroup([], CARPLAY_GROUP_NAME, groupPath);

  const mainGroupKey = project.getFirstProject().firstProject.mainGroup;
  project.addToPbxGroup(newGroup.uuid, mainGroupKey);

  return newGroup.uuid;
}

function findGroupKeyByName(project, name) {
  const groups = project.hash.project.objects.PBXGroup ?? {};
  for (const [key, value] of Object.entries(groups)) {
    if (key.endsWith('_comment')) continue;
    if (value && (value.name === name || value.path === name)) {
      return key;
    }
  }
  return null;
}

function isFileInBuildPhase(project, fileName) {
  // `xcode`'s addSourceFile is not idempotent: even when a PBXFileReference
  // already exists, it appends a fresh PBXBuildFile entry to the sources
  // build phase. The `_comment` sibling for each PBXBuildFile reads
  // `<basename> in Sources`, so we use that as the dedup signal.
  const buildFiles = project.hash.project.objects.PBXBuildFile ?? {};
  const expected = `${fileName} in Sources`;

  for (const [key, value] of Object.entries(buildFiles)) {
    if (!key.endsWith('_comment')) continue;
    if (typeof value === 'string' && value === expected) {
      return true;
    }
  }
  return false;
}

module.exports = function withCarPlay(config) {
  config = withCarPlayEntitlements(config);
  config = withCarPlaySceneManifest(config);
  config = withCarPlayAppDelegate(config);
  config = withCarPlayNativeSources(config);
  return config;
};
