import CarPlay
import Foundation
import MapKit
import UIKit

/// Holds the current CarPlay interface controller plus the latest snapshot
/// of parking data published from React Native, and translates that data
/// into CarPlay-safe templates.
///
/// Templates intentionally stay limited to what Apple permits for parking
/// apps: a list of POIs, a POI map template, and a detail / information
/// template with a small number of large-tap actions.
@objc public final class CarPlayManager: NSObject, CPPointOfInterestTemplateDelegate {
  @objc public static let shared = CarPlayManager()

  // MARK: - Public state surface

  /// Convenience flag the JS side can read on connect.
  @objc public private(set) var isConnected: Bool = false

  /// Optional support phone number rendered as a tap-to-call action.
  @objc public var supportPhoneNumber: String?

  // MARK: - Private state

  private weak var carPlayScene: CPTemplateApplicationScene?
  private weak var interfaceController: CPInterfaceController?
  private var rootListTemplate: CPListTemplate?
  private var poiTemplate: CPPointOfInterestTemplate?

  private var spots: [CarPlayParkingSpot] = []
  private var userLocation: CLLocationCoordinate2D?
  private var status: CarPlayStatus = .loading

  private var connectListeners: [() -> Void] = []
  private var disconnectListeners: [() -> Void] = []
  private var refreshListeners: [() -> Void] = []
  private var selectionListeners: [(String) -> Void] = []
  private var callSupportListeners: [() -> Void] = []

  private override init() {
    super.init()
  }

  // MARK: - Scene lifecycle (called by CarPlaySceneDelegate)

  func sceneDidConnect(_ scene: CPTemplateApplicationScene, interfaceController controller: CPInterfaceController) {
    carPlayScene = scene
    interfaceController = controller
    isConnected = true
    rebuildRootTemplate()
    connectListeners.forEach { $0() }
  }

  func sceneDidDisconnect() {
    carPlayScene = nil
    interfaceController = nil
    rootListTemplate = nil
    poiTemplate = nil
    isConnected = false
    disconnectListeners.forEach { $0() }
  }

  // MARK: - Listener registration (used by RN bridge)
  // `@objc public` so the Objective-C bridge module can attach blocks.

  @objc public func onConnect(_ block: @escaping () -> Void) {
    connectListeners.append(block)
  }

  @objc public func onDisconnect(_ block: @escaping () -> Void) {
    disconnectListeners.append(block)
  }

  @objc public func onRefreshRequested(_ block: @escaping () -> Void) {
    refreshListeners.append(block)
  }

  @objc public func onParkingSelected(_ block: @escaping (String) -> Void) {
    selectionListeners.append(block)
  }

  @objc public func onCallSupportRequested(_ block: @escaping () -> Void) {
    callSupportListeners.append(block)
  }

  // MARK: - Data sync from JS

  @objc public func updateNearbyParking(_ spots: [CarPlayParkingSpot]) {
    self.spots = spots
    if !spots.isEmpty {
      status = .ready
    } else if case .loading = status {
      status = .empty
    }
    rebuildRootTemplate()
  }

  @objc public func updateUserLocation(latitude: Double, longitude: Double) {
    userLocation = CLLocationCoordinate2D(latitude: latitude, longitude: longitude)
  }

  @objc public func updateStatus(_ rawValue: String, message: String?) {
    status = CarPlayStatus(rawValue: rawValue, message: message)
    rebuildRootTemplate()
  }

  // MARK: - Template construction

  private func rebuildRootTemplate() {
    guard let controller = interfaceController else { return }

    let template = makeRootListTemplate()
    rootListTemplate = template

    if controller.rootTemplate is CPListTemplate {
      // Already mounted; just swap items in place.
      template.updateSections(template.sections)
      // CarPlay can't replace items inside an existing list reliably across
      // versions, so set as new root when the structure changes meaningfully.
      controller.setRootTemplate(template, animated: false, completion: nil)
    } else {
      controller.setRootTemplate(template, animated: false, completion: nil)
    }
  }

  private func makeRootListTemplate() -> CPListTemplate {
    let items: [CPListItem]
    let emptyMessage: String?

    switch status {
    case .loading:
      items = []
      emptyMessage = "Finding nearby parking…"
    case .noPermission:
      items = []
      emptyMessage = "Open Parkly on your phone to allow location access."
    case .noAuth:
      items = []
      emptyMessage = "Sign in on Parkly to see nearby parking."
    case .networkError:
      items = [makeRetryItem()]
      emptyMessage = nil
    case .empty:
      items = [makeRetryItem()]
      emptyMessage = "No parking nearby. Pull to retry."
    case .ready:
      items = spots.map(makeListItem)
      emptyMessage = nil
    }

    let section = CPListSection(items: items)
    let template = CPListTemplate(title: "Nearby Parking", sections: [section])
    template.emptyViewTitleVariants = emptyMessage.map { [$0] } ?? []
    template.emptyViewSubtitleVariants = []
    return template
  }

  private func makeRetryItem() -> CPListItem {
    let item = CPListItem(text: "Retry search", detailText: nil)
    item.handler = { [weak self] _, completion in
      self?.refreshListeners.forEach { $0() }
      completion()
    }
    return item
  }

  private func makeListItem(for spot: CarPlayParkingSpot) -> CPListItem {
    let detail = [spot.formattedDistance, spot.priceLabel]
      .compactMap { $0 }
      .joined(separator: " · ")

    let item = CPListItem(text: spot.title, detailText: detail)
    item.handler = { [weak self] _, completion in
      self?.presentDetail(for: spot)
      completion()
    }
    return item
  }

  // MARK: - Detail / information template

  private func presentDetail(for spot: CarPlayParkingSpot) {
    guard let controller = interfaceController else { return }

    var items: [CPInformationItem] = [
      CPInformationItem(title: "Address", detail: spot.addressShort),
    ]

    if let price = spot.priceLabel {
      items.append(CPInformationItem(title: "Price", detail: price))
    }

    if let availability = spot.availabilityLabel, !availability.isEmpty {
      items.append(CPInformationItem(title: "Availability", detail: availability))
    }

    if let distance = spot.formattedDistance {
      items.append(CPInformationItem(title: "Distance", detail: distance))
    }

    var actions: [CPTextButton] = [
      CPTextButton(title: "Navigate", textStyle: .confirm) { [weak self] _ in
        self?.startNavigation(to: spot)
      },
      CPTextButton(title: "Open on phone", textStyle: .normal) { [weak self] _ in
        self?.selectionListeners.forEach { $0(spot.id) }
      },
    ]

    if supportPhoneNumber != nil {
      actions.append(
        CPTextButton(title: "Call support", textStyle: .normal) { [weak self] _ in
          self?.callSupport()
        }
      )
    }

    let template = CPInformationTemplate(
      title: spot.title,
      layout: .leading,
      items: items,
      actions: actions
    )

    controller.pushTemplate(template, animated: true, completion: nil)
  }

  // MARK: - Actions

  private func startNavigation(to spot: CarPlayParkingSpot) {
    let origin = makeOriginMapItem()
    let destination = makeMapItem(for: spot)
    let launchOptions: [String: Any] = [
      MKLaunchOptionsDirectionsModeKey: MKLaunchOptionsDirectionsModeDriving,
      MKLaunchOptionsShowsTrafficKey: true,
    ]

    if let scene = carPlayScene {
      MKMapItem.openMaps(with: [origin, destination], launchOptions: launchOptions, from: scene) { [weak self] didOpen in
        guard !didOpen else { return }
        DispatchQueue.main.async {
          self?.presentParkingMapFallback(for: spot)
        }
      }
      return
    }

    if !MKMapItem.openMaps(with: [origin, destination], launchOptions: launchOptions) {
      presentParkingMapFallback(for: spot)
    }
  }

  private func presentParkingMapFallback(for spot: CarPlayParkingSpot) {
    guard let controller = interfaceController else { return }

    let pointsOfInterest = spots.map { makePointOfInterest(for: $0) }
    let selectedIndex = spots.firstIndex { $0.id == spot.id } ?? 0
    let template = CPPointOfInterestTemplate(
      title: "Parking Map",
      pointsOfInterest: pointsOfInterest.isEmpty ? [makePointOfInterest(for: spot)] : pointsOfInterest,
      selectedIndex: selectedIndex
    )
    template.pointOfInterestDelegate = self
    poiTemplate = template

    controller.pushTemplate(template, animated: true, completion: nil)
  }

  private func makeOriginMapItem() -> MKMapItem {
    guard let userLocation else {
      return MKMapItem.forCurrentLocation()
    }

    let placemark = MKPlacemark(coordinate: userLocation)
    let mapItem = MKMapItem(placemark: placemark)
    mapItem.name = "Current Location"
    return mapItem
  }

  private func makeMapItem(for spot: CarPlayParkingSpot) -> MKMapItem {
    let coordinate = CLLocationCoordinate2D(latitude: spot.latitude, longitude: spot.longitude)
    let placemark = MKPlacemark(coordinate: coordinate)
    let mapItem = MKMapItem(placemark: placemark)
    mapItem.name = spot.title
    return mapItem
  }

  private func makePointOfInterest(for spot: CarPlayParkingSpot) -> CPPointOfInterest {
    let mapItem = makeMapItem(for: spot)

    let subtitle = [spot.formattedDistance, spot.priceLabel]
      .compactMap { $0 }
      .joined(separator: " · ")
    let detailSummary = subtitle.isEmpty ? nil : subtitle

    let pointOfInterest = CPPointOfInterest(
      location: mapItem,
      title: spot.title,
      subtitle: detailSummary,
      summary: spot.addressShort,
      detailTitle: spot.title,
      detailSubtitle: spot.addressShort,
      detailSummary: detailSummary,
      pinImage: nil
    )
    pointOfInterest.userInfo = spot.id
    pointOfInterest.primaryButton = CPTextButton(title: "Open on phone", textStyle: .normal) {
      [weak self] _ in
      self?.selectionListeners.forEach { $0(spot.id) }
    }

    return pointOfInterest
  }

  // MARK: - Point of interest template delegate

  public func pointOfInterestTemplate(
    _: CPPointOfInterestTemplate,
    didChangeMapRegion _: MKCoordinateRegion
  ) {}

  public func pointOfInterestTemplate(
    _: CPPointOfInterestTemplate,
    didSelectPointOfInterest _: CPPointOfInterest
  ) {
  }

  private func callSupport() {
    callSupportListeners.forEach { $0() }
    guard
      let phone = supportPhoneNumber,
      let url = URL(string: "telprompt://\(phone)")
    else { return }

    DispatchQueue.main.async {
      UIApplication.shared.open(url, options: [:], completionHandler: nil)
    }
  }
}

// MARK: - Status

private enum CarPlayStatus {
  case loading
  case ready
  case empty
  case noPermission
  case noAuth
  case networkError

  init(rawValue: String, message _: String?) {
    switch rawValue {
    case "ready": self = .ready
    case "empty": self = .empty
    case "noPermission": self = .noPermission
    case "noAuth": self = .noAuth
    case "networkError": self = .networkError
    default: self = .loading
    }
  }
}
