import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:device_info_plus/device_info_plus.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:http/http.dart' as http;
import 'package:package_info_plus/package_info_plus.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:uuid/uuid.dart';

import 'models.dart';

/// Main analytics class - use static methods to track events
class E2EAnalytics with WidgetsBindingObserver {
  static E2EAnalytics? _instance;
  static const _uuid = Uuid();

  final AnalyticsConfig _config;
  final http.Client _httpClient;

  late SharedPreferences _prefs;
  late String _anonymousId;
  late String _sessionId;
  String? _userId;
  EventContext? _deviceContext;

  final List<AnalyticsEvent> _eventQueue = [];
  Timer? _flushTimer;
  DateTime _lastActivity = DateTime.now();
  bool _initialized = false;

  E2EAnalytics._internal(this._config) : _httpClient = http.Client();

  /// Initialize the analytics SDK
  ///
  /// Call this once at app startup, typically in main() before runApp()
  static Future<void> init({
    required String endpoint,
    required String projectId,
    bool debug = false,
    int flushAt = 20,
    Duration flushInterval = const Duration(seconds: 30),
    Duration sessionTimeout = const Duration(minutes: 30),
    bool trackAppLifecycle = true,
    bool trackScreenViews = false,
  }) async {
    final config = AnalyticsConfig(
      endpoint: endpoint.endsWith('/') ? endpoint.substring(0, endpoint.length - 1) : endpoint,
      projectId: projectId,
      debug: debug,
      flushAt: flushAt,
      flushInterval: flushInterval,
      sessionTimeout: sessionTimeout,
      trackAppLifecycle: trackAppLifecycle,
      trackScreenViews: trackScreenViews,
    );

    _instance = E2EAnalytics._internal(config);
    await _instance!._initialize();
  }

  Future<void> _initialize() async {
    _prefs = await SharedPreferences.getInstance();

    // Get or create anonymous ID
    _anonymousId = _prefs.getString('e2e_anonymous_id') ?? '';
    if (_anonymousId.isEmpty) {
      _anonymousId = _uuid.v4();
      await _prefs.setString('e2e_anonymous_id', _anonymousId);
    }

    // Get stored user ID
    _userId = _prefs.getString('e2e_user_id');

    // Start new session
    await _startNewSession();

    // Collect device context
    await _collectDeviceContext();

    // Setup flush timer
    _flushTimer = Timer.periodic(_config.flushInterval, (_) => _flush());

    // Track app lifecycle
    if (_config.trackAppLifecycle) {
      WidgetsBinding.instance.addObserver(this);
      _trackEvent('app_opened');
    }

    _initialized = true;
    _log('Analytics initialized');
  }

  Future<void> _collectDeviceContext() async {
    try {
      final packageInfo = await PackageInfo.fromPlatform();
      final deviceInfo = DeviceInfoPlugin();

      String? platform;
      String? os;
      String? osVersion;
      String? deviceModel;

      if (kIsWeb) {
        platform = 'web';
        final webInfo = await deviceInfo.webBrowserInfo;
        os = webInfo.browserName.name;
        osVersion = webInfo.appVersion;
      } else if (Platform.isIOS) {
        platform = 'ios';
        final iosInfo = await deviceInfo.iosInfo;
        os = 'iOS';
        osVersion = iosInfo.systemVersion;
        deviceModel = iosInfo.model;
      } else if (Platform.isAndroid) {
        platform = 'android';
        final androidInfo = await deviceInfo.androidInfo;
        os = 'Android';
        osVersion = androidInfo.version.release;
        deviceModel = androidInfo.model;
      } else if (Platform.isMacOS) {
        platform = 'macos';
        os = 'macOS';
      } else if (Platform.isWindows) {
        platform = 'windows';
        os = 'Windows';
      } else if (Platform.isLinux) {
        platform = 'linux';
        os = 'Linux';
      }

      _deviceContext = EventContext(
        platform: platform,
        os: os,
        osVersion: osVersion,
        deviceModel: deviceModel,
        appVersion: packageInfo.version,
        locale: PlatformDispatcher.instance.locale.toString(),
        timezone: DateTime.now().timeZoneName,
      );
    } catch (e) {
      _log('Failed to collect device context: $e');
    }
  }

  Future<void> _startNewSession() async {
    _sessionId = _uuid.v4();
    _lastActivity = DateTime.now();

    // Notify server of session start
    try {
      final response = await _httpClient.post(
        Uri.parse('${_config.endpoint}/v1/session/start'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'project_id': _config.projectId,
          'session_id': _sessionId,
          'anonymous_id': _anonymousId,
          if (_userId != null) 'user_id': _userId,
          if (_deviceContext != null) 'context': _deviceContext!.toJson(),
        }),
      );

      if (response.statusCode != 200) {
        _log('Failed to start session: ${response.body}');
      }
    } catch (e) {
      _log('Failed to start session: $e');
    }

    _log('Session started: $_sessionId');
  }

  void _checkSession() {
    final now = DateTime.now();
    if (now.difference(_lastActivity) > _config.sessionTimeout) {
      _startNewSession();
    }
    _lastActivity = now;
  }

  /// Track an event
  ///
  /// ```dart
  /// E2EAnalytics.track('purchase_completed', properties: {
  ///   'product_id': '123',
  ///   'price': 29.99,
  /// });
  /// ```
  static void track(String eventName, {Map<String, dynamic>? properties}) {
    _instance?._trackEvent(eventName, properties: properties);
  }

  void _trackEvent(String eventName, {Map<String, dynamic>? properties}) {
    _checkSession();

    final event = AnalyticsEvent(
      eventName: eventName,
      properties: properties,
      context: _deviceContext,
    );

    _eventQueue.add(event);
    _log('Event queued: $eventName');

    if (_eventQueue.length >= _config.flushAt) {
      _flush();
    }
  }

  /// Identify the current user
  ///
  /// Call this when a user logs in or when you know who they are.
  ///
  /// ```dart
  /// E2EAnalytics.identify('user-123', traits: {
  ///   'email': 'user@example.com',
  ///   'plan': 'premium',
  /// });
  /// ```
  static Future<void> identify(String userId, {Map<String, dynamic>? traits}) async {
    await _instance?._identify(userId, traits: traits);
  }

  Future<void> _identify(String userId, {Map<String, dynamic>? traits}) async {
    _userId = userId;
    await _prefs.setString('e2e_user_id', userId);

    try {
      final response = await _httpClient.post(
        Uri.parse('${_config.endpoint}/v1/identify'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'project_id': _config.projectId,
          'user_id': userId,
          'anonymous_id': _anonymousId,
          if (traits != null) 'traits': traits,
        }),
      );

      if (response.statusCode != 200) {
        _log('Failed to identify user: ${response.body}');
      } else {
        _log('User identified: $userId');
      }
    } catch (e) {
      _log('Failed to identify user: $e');
    }
  }

  /// Reset the current user (call on logout)
  ///
  /// This clears the user ID and starts a new session with a new anonymous ID.
  static Future<void> reset() async {
    await _instance?._reset();
  }

  Future<void> _reset() async {
    await _flush();

    _userId = null;
    await _prefs.remove('e2e_user_id');

    // Generate new anonymous ID
    _anonymousId = _uuid.v4();
    await _prefs.setString('e2e_anonymous_id', _anonymousId);

    // Start new session
    await _startNewSession();

    _log('Analytics reset');
  }

  /// Track a screen view
  ///
  /// ```dart
  /// E2EAnalytics.screen('HomeScreen', properties: {'tab': 'feed'});
  /// ```
  static void screen(String screenName, {Map<String, dynamic>? properties}) {
    _instance?._screen(screenName, properties: properties);
  }

  void _screen(String screenName, {Map<String, dynamic>? properties}) {
    final mergedProperties = {
      'screen_name': screenName,
      ...?properties,
    };
    _trackEvent('screen_view', properties: mergedProperties);
  }

  /// Manually flush queued events
  static Future<void> flush() async {
    await _instance?._flush();
  }

  Future<void> _flush() async {
    if (_eventQueue.isEmpty) return;

    final events = List<AnalyticsEvent>.from(_eventQueue);
    _eventQueue.clear();

    try {
      final response = await _httpClient.post(
        Uri.parse('${_config.endpoint}/v1/track/batch'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'project_id': _config.projectId,
          'events': events
              .map((e) => e.toJson(
                    projectId: _config.projectId,
                    sessionId: _sessionId,
                    anonymousId: _anonymousId,
                    userId: _userId,
                  ))
              .toList(),
        }),
      );

      if (response.statusCode != 200) {
        _log('Failed to flush events: ${response.body}');
        // Re-add events to queue on failure
        _eventQueue.insertAll(0, events);
      } else {
        _log('Flushed ${events.length} events');
      }
    } catch (e) {
      _log('Failed to flush events: $e');
      // Re-add events to queue on failure
      _eventQueue.insertAll(0, events);
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    switch (state) {
      case AppLifecycleState.resumed:
        _checkSession();
        _trackEvent('app_resumed');
        break;
      case AppLifecycleState.paused:
        _trackEvent('app_backgrounded');
        _flush();
        break;
      case AppLifecycleState.detached:
        _trackEvent('app_closed');
        _flush();
        _endSession();
        break;
      default:
        break;
    }
  }

  Future<void> _endSession() async {
    try {
      await _httpClient.post(
        Uri.parse('${_config.endpoint}/v1/session/end'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'project_id': _config.projectId,
          'session_id': _sessionId,
        }),
      );
    } catch (e) {
      _log('Failed to end session: $e');
    }
  }

  /// Dispose of the analytics instance
  static void dispose() {
    _instance?._dispose();
    _instance = null;
  }

  void _dispose() {
    _flushTimer?.cancel();
    _flush();
    _endSession();
    if (_config.trackAppLifecycle) {
      WidgetsBinding.instance.removeObserver(this);
    }
    _httpClient.close();
  }

  void _log(String message) {
    if (_config.debug) {
      debugPrint('[E2EAnalytics] $message');
    }
  }

  /// Get the current anonymous ID
  static String? get anonymousId => _instance?._anonymousId;

  /// Get the current user ID
  static String? get userId => _instance?._userId;

  /// Get the current session ID
  static String? get sessionId => _instance?._sessionId;

  /// Check if analytics is initialized
  static bool get isInitialized => _instance?._initialized ?? false;
}
