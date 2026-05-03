# Welcome to your Expo app 👋

This is an [Expo](https://expo.dev) project created with [`create-expo-app`](https://www.npmjs.com/package/create-expo-app).

## Get started

1. Install dependencies

   ```bash
   npm install
   ```

2. Create a local environment file

   ```bash
   cp .env.example .env
   ```

   The frontend uses one API mode for all endpoint families:
   - `EXPO_PUBLIC_API_MODE=mock` uses local mock repositories for auth, parking, admin, and profile data.
   - `EXPO_PUBLIC_API_MODE=http` sends API requests to `EXPO_PUBLIC_API_URL`.

   `EXPO_PUBLIC_API_URL` is required in `http` mode. Local development can use `http://localhost:8080`; staging and production builds must use a remote HTTPS URL. If you need to test a development backend exposed on a public HTTP IP, set `EXPO_PUBLIC_ALLOW_INSECURE_API_URL=true` in `.env`.

3. Start the app

   ```bash
   npx expo start
   ```

In the output, you'll find options to open the app in a

- [development build](https://docs.expo.dev/develop/development-builds/introduction/)
- [Android emulator](https://docs.expo.dev/workflow/android-studio-emulator/)
- [iOS simulator](https://docs.expo.dev/workflow/ios-simulator/)
- [Expo Go](https://expo.dev/go), a limited sandbox for trying out app development with Expo

You can start developing by editing the files inside the **app** directory. This project uses [file-based routing](https://docs.expo.dev/router/introduction).

## Security checks

Security tooling and CI setup are documented in [SECURITY.md](./SECURITY.md).

Common local commands:

```bash
npm run security:audit:report
npm run security:semgrep
npm run security:osv
npm run security:scan
```

## Learn more

To learn more about developing your project with Expo, look at the following resources:

- [Expo documentation](https://docs.expo.dev/): Learn fundamentals, or go into advanced topics with our [guides](https://docs.expo.dev/guides).
- [Learn Expo tutorial](https://docs.expo.dev/tutorial/introduction/): Follow a step-by-step tutorial where you'll create a project that runs on Android, iOS, and the web.

## Join the community

Join our community of developers creating universal apps.

- [Expo on GitHub](https://github.com/expo/expo): View our open source platform and contribute.
- [Discord community](https://chat.expo.dev): Chat with Expo users and ask questions.
