import React
import UIKit

/// Foreground iPhone scene delegate used when CarPlay enables iOS scene
/// lifecycle support. The React Native root must be attached to a
/// scene-owned UIWindow; an AppDelegate-owned window is not visible once a
/// UIApplicationSceneManifest is present.
public final class PhoneSceneDelegate: UIResponder, UIWindowSceneDelegate {
  public var window: UIWindow?

  public func scene(
    _ scene: UIScene,
    willConnectTo _: UISceneSession,
    options connectionOptions: UIScene.ConnectionOptions
  ) {
    guard let windowScene = scene as? UIWindowScene else { return }
    guard let appDelegate = UIApplication.shared.delegate as? AppDelegate else { return }
    guard let factory = appDelegate.reactNativeFactory else { return }

    let window = UIWindow(windowScene: windowScene)
    appDelegate.window = window

    factory.startReactNative(
      withModuleName: "main",
      in: window,
      launchOptions: makeLaunchOptions(connectionOptions)
    )

    self.window = window
    window.makeKeyAndVisible()

    replayConnectionOptions(connectionOptions)
  }

  public func scene(_: UIScene, openURLContexts URLContexts: Set<UIOpenURLContext>) {
    URLContexts.forEach(forwardURLContext)
  }

  public func scene(
    _: UIScene,
    continue userActivity: NSUserActivity
  ) {
    forwardUserActivity(userActivity)
  }

  private func makeLaunchOptions(
    _ connectionOptions: UIScene.ConnectionOptions
  ) -> [UIApplication.LaunchOptionsKey: Any]? {
    var launchOptions: [UIApplication.LaunchOptionsKey: Any] = [:]

    if let urlContext = connectionOptions.urlContexts.first {
      launchOptions[.url] = urlContext.url

      if let sourceApplication = urlContext.options.sourceApplication {
        launchOptions[.sourceApplication] = sourceApplication
      }

      if let annotation = urlContext.options.annotation {
        launchOptions[.annotation] = annotation
      }
    }

    if let userActivity = connectionOptions.userActivities.first {
      launchOptions[.userActivityDictionary] = [
        UIApplication.LaunchOptionsKey.userActivityType: userActivity.activityType,
        "UIApplicationLaunchOptionsUserActivityKey": userActivity,
      ]
    }

    return launchOptions.isEmpty ? nil : launchOptions
  }

  private func replayConnectionOptions(_ connectionOptions: UIScene.ConnectionOptions) {
    connectionOptions.urlContexts.forEach(forwardURLContext)
    connectionOptions.userActivities.forEach { userActivity in
      forwardUserActivity(userActivity)
    }
  }

  private func forwardURLContext(_ context: UIOpenURLContext) {
    var options: [UIApplication.OpenURLOptionsKey: Any] = [:]

    if let sourceApplication = context.options.sourceApplication {
      options[.sourceApplication] = sourceApplication
    }

    if let annotation = context.options.annotation {
      options[.annotation] = annotation
    }

    forwardURL(context.url, options: options)
  }

  @discardableResult
  private func forwardURL(_ url: URL, options: [UIApplication.OpenURLOptionsKey: Any]) -> Bool {
    guard let appDelegate = UIApplication.shared.delegate as? AppDelegate else {
      return RCTLinkingManager.application(UIApplication.shared, open: url, options: options)
    }

    return appDelegate.application(UIApplication.shared, open: url, options: options)
  }

  @discardableResult
  private func forwardUserActivity(_ userActivity: NSUserActivity) -> Bool {
    guard let appDelegate = UIApplication.shared.delegate as? AppDelegate else {
      return RCTLinkingManager.application(
        UIApplication.shared,
        continue: userActivity,
        restorationHandler: { _ in }
      )
    }

    return appDelegate.application(
      UIApplication.shared,
      continue: userActivity,
      restorationHandler: { _ in }
    )
  }
}
