import CarPlay
import UIKit

/// CarPlay scene delegate. Selected by Info.plist's `UIApplicationSceneManifest`
/// for the role `CPTemplateApplicationSceneSessionRoleApplication`.
///
/// All template work is delegated to `CarPlayManager` so the scene delegate
/// can stay a thin lifecycle adapter.
public final class CarPlaySceneDelegate: UIResponder, CPTemplateApplicationSceneDelegate {
  public func templateApplicationScene(
    _ templateApplicationScene: CPTemplateApplicationScene,
    didConnect interfaceController: CPInterfaceController
  ) {
    CarPlayManager.shared.sceneDidConnect(templateApplicationScene, interfaceController: interfaceController)
  }

  public func templateApplicationScene(
    _: CPTemplateApplicationScene,
    didDisconnectInterfaceController _: CPInterfaceController
  ) {
    CarPlayManager.shared.sceneDidDisconnect()
  }
}
