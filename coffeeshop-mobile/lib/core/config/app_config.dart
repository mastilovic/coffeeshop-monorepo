class AppConfig {
  AppConfig._();

  static bool _initialized = false;

  static const String appName = 'Find: Cafes & Events';
  static const String appShortName = 'Find';
  static const String packageName = 'com.coffeeshop.mobile';
  static const String privacyPolicyUrl =
      'https://app.kafenerija.online/privacy-policy';
  static const String termsOfServiceUrl =
      'https://app.kafenerija.online/terms-of-service';

  static void initialize() {
    if (_initialized) return;
    _initialized = true;
  }
}
