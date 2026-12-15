import 'package:coffeeshop_mobile/core/auth/auth_notifier.dart';
import 'package:coffeeshop_mobile/core/auth/auth_service.dart';
import 'package:coffeeshop_mobile/data/models/birthday_dto.dart';
import 'package:coffeeshop_mobile/features/auth/register_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

class _FakeAuthService implements AuthService {
  @override
  Stream<AuthState> get authStateChanges => const Stream.empty();

  @override
  Future<void> tryAutoLogin() async {}

  @override
  dynamic noSuchMethod(Invocation invocation) => throw UnimplementedError();
}

class _RecordingAuthNotifier extends AuthNotifier {
  _RecordingAuthNotifier() : super(authService: _FakeAuthService());

  BirthdayDto? birthday;
  bool called = false;

  @override
  Future<void> register({
    required String name,
    required String username,
    required String email,
    required String password,
    required String role,
    BirthdayDto? birthday,
  }) async {
    called = true;
    this.birthday = birthday;
  }
}

void main() {
  testWidgets(
    'sends a birthday when month and day are set and omits it when blank',
    (tester) async {
      final auth = _RecordingAuthNotifier();
      await tester.pumpWidget(
        ProviderScope(
          overrides: [authNotifierProvider.overrideWith((ref) => auth)],
          child: const MaterialApp(home: RegisterScreen()),
        ),
      );

      await tester.enterText(
        find.widgetWithText(TextFormField, 'Full Name'),
        'Ada',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Username'),
        'ada',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Email'),
        'ada@example.com',
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Password'),
        'secret1',
      );
      await tester.enterText(find.byKey(const Key('birthday-month')), '3');
      await tester.enterText(find.byKey(const Key('birthday-day')), '14');
      await tester.enterText(find.byKey(const Key('birthday-year')), '1990');
      await tester.ensureVisible(find.text('Register'));
      await tester.tap(find.text('Register'));
      await tester.pumpAndSettle();

      expect(auth.called, isTrue);
      expect(auth.birthday, const BirthdayDto(month: 3, day: 14, year: 1990));

      auth.called = false;
      auth.birthday = const BirthdayDto(month: 1, day: 1);
      await tester.enterText(find.byKey(const Key('birthday-month')), '');
      await tester.enterText(find.byKey(const Key('birthday-day')), '');
      await tester.enterText(find.byKey(const Key('birthday-year')), '');
      await tester.tap(find.text('Register'));
      await tester.pumpAndSettle();
      expect(auth.birthday, isNull);
    },
  );
}
