/// Self-hosted analytics SDK for Flutter
///
/// Track events, sessions, and user behavior in your Flutter apps.
///
/// ```dart
/// // Initialize
/// await E2EAnalytics.init(
///   endpoint: 'https://analytics.yourapp.com',
///   projectId: 'your-project-id',
/// );
///
/// // Track events
/// E2EAnalytics.track('button_clicked', properties: {'button': 'signup'});
///
/// // Identify users
/// E2EAnalytics.identify('user-123', traits: {'plan': 'premium'});
/// ```
library e2e_analytics;

export 'src/analytics.dart';
export 'src/models.dart';
