import Foundation

/// Plain value type that mirrors the parking-spot payload sent from JS.
/// Kept intentionally tiny — CarPlay only renders short, glanceable text.
@objc public final class CarPlayParkingSpot: NSObject {
  @objc public let id: String
  @objc public let title: String
  @objc public let addressShort: String
  @objc public let latitude: Double
  @objc public let longitude: Double
  @objc public let formattedDistance: String?
  @objc public let priceLabel: String?
  @objc public let availabilityLabel: String?

  @objc public init(
    id: String,
    title: String,
    addressShort: String,
    latitude: Double,
    longitude: Double,
    formattedDistance: String?,
    priceLabel: String?,
    availabilityLabel: String?
  ) {
    self.id = id
    self.title = title
    self.addressShort = addressShort
    self.latitude = latitude
    self.longitude = longitude
    self.formattedDistance = formattedDistance
    self.priceLabel = priceLabel
    self.availabilityLabel = availabilityLabel
    super.init()
  }

  /// Decode a dictionary as it arrives from React Native. Bridged to Obj-C
  /// as `+fromWithDictionary:` so the bridge module can construct values.
  /// Required keys: id, title, addressShort, latitude, longitude.
  /// Returns nil if any required field is missing or malformed.
  @objc public static func from(dictionary dict: [String: Any]) -> CarPlayParkingSpot? {
    guard
      let id = dict["id"] as? String,
      let title = dict["title"] as? String,
      let addressShort = dict["addressShort"] as? String,
      let latitude = dict["latitude"] as? Double,
      let longitude = dict["longitude"] as? Double
    else { return nil }

    return CarPlayParkingSpot(
      id: id,
      title: title,
      addressShort: addressShort,
      latitude: latitude,
      longitude: longitude,
      formattedDistance: dict["formattedDistance"] as? String,
      priceLabel: dict["priceLabel"] as? String,
      availabilityLabel: dict["availabilityLabel"] as? String
    )
  }
}
