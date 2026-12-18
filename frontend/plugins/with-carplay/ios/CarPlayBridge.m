// React Native bridge module for CarPlay. Implemented in Objective-C so it
// can `#import <React/RCTEventEmitter.h>` directly — Swift would need
// `RCTEventEmitter` exposed via the bridging header, which Expo regenerates
// on every `expo prebuild` and is therefore fragile to modify.
//
// All UI / state work lives in the Swift `CarPlayManager`; this file is a
// thin adapter between RN and that manager.

#import <React/RCTBridgeModule.h>
#import <React/RCTEventEmitter.h>

#if __has_include("frontend-Swift.h")
#import "frontend-Swift.h"
#elif __has_include(<frontend-Swift.h>)
#import <frontend-Swift.h>
#endif

@interface CarPlayBridge : RCTEventEmitter <RCTBridgeModule>
@end

@implementation CarPlayBridge {
  BOOL _hasListeners;
}

RCT_EXPORT_MODULE();

+ (BOOL)requiresMainQueueSetup {
  return YES;
}

- (instancetype)init {
  if ((self = [super init])) {
    __weak __typeof(self) weakSelf = self;
    CarPlayManager *manager = CarPlayManager.shared;

    [manager onConnect:^{
      [weakSelf emitEvent:@"CarPlayDidConnect" body:nil];
    }];
    [manager onDisconnect:^{
      [weakSelf emitEvent:@"CarPlayDidDisconnect" body:nil];
    }];
    [manager onRefreshRequested:^{
      [weakSelf emitEvent:@"CarPlayRequestRefresh" body:nil];
    }];
    [manager onParkingSelected:^(NSString *identifier) {
      [weakSelf emitEvent:@"CarPlaySelectParking" body:@{ @"id": identifier ?: @"" }];
    }];
    [manager onCallSupportRequested:^{
      [weakSelf emitEvent:@"CarPlayCallSupport" body:nil];
    }];
  }
  return self;
}

- (NSArray<NSString *> *)supportedEvents {
  return @[
    @"CarPlayDidConnect",
    @"CarPlayDidDisconnect",
    @"CarPlayRequestRefresh",
    @"CarPlaySelectParking",
    @"CarPlayCallSupport",
  ];
}

- (void)startObserving {
  _hasListeners = YES;
}

- (void)stopObserving {
  _hasListeners = NO;
}

- (void)emitEvent:(NSString *)name body:(id)body {
  if (!_hasListeners) {
    return;
  }
  [self sendEventWithName:name body:body];
}

#pragma mark - JS-callable methods

RCT_EXPORT_METHOD(setNearbyParking:(NSArray *)rawSpots) {
  NSMutableArray<CarPlayParkingSpot *> *parsed = [NSMutableArray arrayWithCapacity:rawSpots.count];
  for (id entry in rawSpots) {
    if (![entry isKindOfClass:NSDictionary.class]) {
      continue;
    }
    CarPlayParkingSpot *spot = [CarPlayParkingSpot fromDictionary:(NSDictionary *)entry];
    if (spot != nil) {
      [parsed addObject:spot];
    }
  }

  dispatch_async(dispatch_get_main_queue(), ^{
    [CarPlayManager.shared updateNearbyParking:parsed];
  });
}

RCT_EXPORT_METHOD(setUserLocation:(NSDictionary *)payload) {
  id latitudeValue = payload[@"latitude"];
  id longitudeValue = payload[@"longitude"];
  if (![latitudeValue isKindOfClass:NSNumber.class] || ![longitudeValue isKindOfClass:NSNumber.class]) {
    return;
  }

  double latitude = [latitudeValue doubleValue];
  double longitude = [longitudeValue doubleValue];

  dispatch_async(dispatch_get_main_queue(), ^{
    [CarPlayManager.shared updateUserLocationWithLatitude:latitude longitude:longitude];
  });
}

RCT_EXPORT_METHOD(setStatus:(NSString *)status message:(NSString *)message) {
  dispatch_async(dispatch_get_main_queue(), ^{
    [CarPlayManager.shared updateStatus:status message:message];
  });
}

RCT_EXPORT_METHOD(setSupportPhone:(NSString *)phone) {
  CarPlayManager.shared.supportPhoneNumber = phone;
}

RCT_EXPORT_METHOD(getInitialState:(RCTPromiseResolveBlock)resolve
                  rejecter:(RCTPromiseRejectBlock)reject) {
  resolve(@{ @"isConnected": @(CarPlayManager.shared.isConnected) });
}

@end
