const { createRunOncePlugin, withPodfile, withXcodeProject } = require('expo/config-plugins');

const PLUGIN_NAME = 'with-ios-path-space-fixes';
const VERSION = '1.1.0';

const PODFILE_MARKER_BEGIN = '# @generated begin with-expo-constants-path-fix';
const BUNDLE_PHASE_MARKER =
  '# Keep React Native path resolution quoted so repos with spaces still build.';
const BUNDLE_PHASE_NAME = '"Bundle React Native code and images"';
const REACT_NATIVE_XCODE_INVOCATION =
  "`\"$NODE_BINARY\" --print \"require('path').dirname(require.resolve('react-native/package.json')) + '/scripts/react-native-xcode.sh'\"`";

const PODFILE_SNIPPET = [
  `    ${PODFILE_MARKER_BEGIN}`,
  '    installer.pods_project.targets.each do |target|',
  "      next unless target.name == 'EXConstants'",
  '',
  '      target.shell_script_build_phases.each do |phase|',
  "        next unless phase.name == '[CP-User] Generate app.config for prebuilt Constants.manifest'",
  '',
  "        phase.shell_script = <<~'SCRIPT'",
  '          set -eo pipefail',
  '',
  '          DEST="$CONFIGURATION_BUILD_DIR"',
  '          RESOURCE_BUNDLE_NAME="EXConstants.bundle"',
  '          EXPO_CONSTANTS_PACKAGE_DIR="$(cd "$PODS_TARGET_SRCROOT/.." && pwd -P)"',
  '',
  '          # Keep Xcode path handling quoted so repos with spaces still build.',
  '          PROJECT_DIR_BASENAME="$(basename "$PROJECT_DIR")"',
  '          if [ "x$PROJECT_DIR_BASENAME" != "xPods" ]; then',
  '            exit 0',
  '          fi',
  '',
  '          PROJECT_ROOT="${PROJECT_ROOT:-"$PROJECT_DIR/../.."}"',
  '          cd "$PROJECT_ROOT" || exit 1',
  '',
  '          if [ "$BUNDLE_FORMAT" = "shallow" ]; then',
  '            RESOURCE_DEST="$DEST/$RESOURCE_BUNDLE_NAME"',
  '          elif [ "$BUNDLE_FORMAT" = "deep" ]; then',
  '            RESOURCE_DEST="$DEST/$RESOURCE_BUNDLE_NAME/Contents/Resources"',
  '            mkdir -p "$RESOURCE_DEST"',
  '          else',
  '            echo "Unsupported bundle format: $BUNDLE_FORMAT"',
  '            exit 1',
  '          fi',
  '',
  '          "$EXPO_CONSTANTS_PACKAGE_DIR/scripts/with-node.sh" \\',
  '            "$EXPO_CONSTANTS_PACKAGE_DIR/scripts/getAppConfig.js" \\',
  '            "$PROJECT_ROOT" \\',
  '            "$RESOURCE_DEST"',
  '        SCRIPT',
  '      end',
  '    end',
].join('\n');

const BUNDLE_PHASE_INVOCATION = [
  BUNDLE_PHASE_MARKER,
  'RN_XCODE_SCRIPT="$("$NODE_BINARY" --print "require(\'path\').dirname(require.resolve(\'react-native/package.json\')) + \'/scripts/react-native-xcode.sh\'")"',
  '"$RN_XCODE_SCRIPT"',
].join('\n');

function patchPodfile(contents) {
  if (contents.includes(PODFILE_MARKER_BEGIN)) {
    return contents;
  }

  const reactNativePostInstallCall = /(\s+react_native_post_install\(\n[\s\S]*?\n\s+\))/m;

  if (!reactNativePostInstallCall.test(contents)) {
    throw new Error(
      'Cannot apply the Expo Constants path fix because the generated iOS Podfile no longer matches the expected Expo template.',
    );
  }

  return contents.replace(reactNativePostInstallCall, `$1\n\n${PODFILE_SNIPPET}`);
}

function patchBundleShellScript(script) {
  if (script.includes(BUNDLE_PHASE_MARKER)) {
    return script;
  }

  if (!script.includes(REACT_NATIVE_XCODE_INVOCATION)) {
    throw new Error(
      'Cannot apply the React Native bundle script path fix because the generated Xcode build phase no longer matches the expected Expo template.',
    );
  }

  return script.replace(REACT_NATIVE_XCODE_INVOCATION, BUNDLE_PHASE_INVOCATION);
}

function patchXcodeProject(project) {
  const shellScriptBuildPhases = project.hash.project.objects.PBXShellScriptBuildPhase ?? {};
  let didPatchBundlePhase = false;

  for (const [key, phase] of Object.entries(shellScriptBuildPhases)) {
    if (key.endsWith('_comment') || !phase || phase.name !== BUNDLE_PHASE_NAME) {
      continue;
    }

    const script = JSON.parse(phase.shellScript);
    const patchedScript = patchBundleShellScript(script);
    if (patchedScript !== script) {
      phase.shellScript = JSON.stringify(patchedScript);
    }
    didPatchBundlePhase = true;
  }

  if (!didPatchBundlePhase) {
    throw new Error(
      'Cannot apply the React Native bundle script path fix because the generated iOS project no longer contains the expected "Bundle React Native code and images" phase.',
    );
  }

  return project;
}

function withExpoConstantsPathFix(config) {
  config = withPodfile(config, (config) => {
    config.modResults.contents = patchPodfile(config.modResults.contents);
    return config;
  });

  config = withXcodeProject(config, (config) => {
    config.modResults = patchXcodeProject(config.modResults);
    return config;
  });

  return config;
}

module.exports = createRunOncePlugin(withExpoConstantsPathFix, PLUGIN_NAME, VERSION);
