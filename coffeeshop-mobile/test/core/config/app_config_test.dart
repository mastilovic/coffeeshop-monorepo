import 'package:coffeeshop_mobile/core/config/app_config.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('AppConfig brand', () {
    test('appName is the full product name', () {
      expect(AppConfig.appName, 'Find: Cafes & Events');
    });

    test('appShortName is the short product name', () {
      expect(AppConfig.appShortName, 'Find');
    });

    test('privacyPolicyUrl is the canonical hosted policy', () {
      expect(
        AppConfig.privacyPolicyUrl,
        'https://app.kafenerija.online/privacy-policy',
      );
    });

    test('termsOfServiceUrl is the canonical hosted terms', () {
      expect(
        AppConfig.termsOfServiceUrl,
        'https://app.kafenerija.online/terms-of-service',
      );
    });
  });
}
