/// Configuration for the analytics SDK
class AnalyticsConfig {
  /// The analytics server endpoint (e.g., https://analytics.yourapp.com)
  final String endpoint;

  /// Your project ID
  final String projectId;

  /// Enable debug logging
  final bool debug;

  /// Flush events automatically after this many events
  final int flushAt;

  /// Flush events automatically after this duration
  final Duration flushInterval;

  /// Session timeout - start new session after this duration of inactivity
  final Duration sessionTimeout;

  /// Automatically track app lifecycle events
  final bool trackAppLifecycle;

  /// Automatically track screen views
  final bool trackScreenViews;

  const AnalyticsConfig({
    required this.endpoint,
    required this.projectId,
    this.debug = false,
    this.flushAt = 20,
    this.flushInterval = const Duration(seconds: 30),
    this.sessionTimeout = const Duration(minutes: 30),
    this.trackAppLifecycle = true,
    this.trackScreenViews = false,
  });
}

/// Context information sent with each event
class EventContext {
  final String? platform;
  final String? os;
  final String? osVersion;
  final String? deviceModel;
  final String? appVersion;
  final String? locale;
  final String? timezone;
  final String? screenName;

  const EventContext({
    this.platform,
    this.os,
    this.osVersion,
    this.deviceModel,
    this.appVersion,
    this.locale,
    this.timezone,
    this.screenName,
  });

  Map<String, dynamic> toJson() {
    return {
      if (platform != null) 'platform': platform,
      if (os != null) 'os': os,
      if (osVersion != null) 'os_version': osVersion,
      if (deviceModel != null) 'device_model': deviceModel,
      if (appVersion != null) 'app_version': appVersion,
      if (locale != null) 'locale': locale,
      if (timezone != null) 'timezone': timezone,
      if (screenName != null) 'screen_name': screenName,
    };
  }
}

/// A tracked event
class AnalyticsEvent {
  final String eventName;
  final Map<String, dynamic>? properties;
  final EventContext? context;
  final DateTime timestamp;

  AnalyticsEvent({
    required this.eventName,
    this.properties,
    this.context,
    DateTime? timestamp,
  }) : timestamp = timestamp ?? DateTime.now();

  Map<String, dynamic> toJson({
    required String projectId,
    required String sessionId,
    required String anonymousId,
    String? userId,
  }) {
    return {
      'project_id': projectId,
      'session_id': sessionId,
      'anonymous_id': anonymousId,
      if (userId != null) 'user_id': userId,
      'event_name': eventName,
      if (properties != null) 'properties': properties,
      if (context != null) 'context': context!.toJson(),
      'timestamp': timestamp.toUtc().toIso8601String(),
    };
  }
}
