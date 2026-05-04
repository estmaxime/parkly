const fs = require('fs');
const path = require('path');

const appJson = require('./app.json');

const config = JSON.parse(JSON.stringify(appJson));

const projectRoot = process.cwd();
const androidGoogleServicesFile = './google-services.json';
const iosGoogleServicesFile = './GoogleService-Info.plist';

if (fs.existsSync(path.join(projectRoot, 'google-services.json'))) {
  config.expo.android.googleServicesFile = androidGoogleServicesFile;
}

if (fs.existsSync(path.join(projectRoot, 'GoogleService-Info.plist'))) {
  config.expo.ios.googleServicesFile = iosGoogleServicesFile;
}

module.exports = config;
