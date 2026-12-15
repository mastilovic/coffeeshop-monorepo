import 'package:coffeeshop_mobile/core/auth/auth_notifier.dart';
import 'package:coffeeshop_mobile/core/auth/auth_service.dart';
import 'package:coffeeshop_mobile/data/models/birthday_dto.dart';
import 'package:coffeeshop_mobile/data/models/user_profile_response_dto.dart';
import 'package:coffeeshop_mobile/data/services/profile_api_service.dart';
import 'package:coffeeshop_mobile/data/services/reservation_api_service.dart';
import 'package:coffeeshop_mobile/data/services/retention_api_service.dart';
import 'package:coffeeshop_mobile/data/services/review_api_service.dart';
import 'package:coffeeshop_mobile/data/services/user_api_service.dart';
import 'package:coffeeshop_mobile/features/profile/profile_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';

class _FakeAuthService implements AuthService {
  @override
  Stream<AuthState> get authStateChanges => const Stream.empty();

  @override
  Future<void> tryAutoLogin() async {}

  @override
  Future<void> refreshProfile() async {}

  @override
  dynamic noSuchMethod(Invocation invocation) => throw UnimplementedError();
}

class _TestAuthNotifier extends AuthNotifier {
  _TestAuthNotifier(AuthState initialState)
    : super(authService: _FakeAuthService()) {
    state = initialState;
  }
}

class _MockReservations extends Mock implements ReservationApiService {}

class _MockReviews extends Mock implements ReviewApiService {}

class _FakeUsers implements UserApiService {
  @override
  Future<void> update(String id, Map<String, dynamic> data) async {}

  @override
  dynamic noSuchMethod(Invocation invocation) => throw UnimplementedError();
}

class _FakeProfile implements ProfileApiService {
  Object? error;
  Map<String, dynamic>? last;

  @override
  Future<void> updateProfile(Map<String, dynamic> data) async {
    last = data;
    if (error != null) throw error!;
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => throw UnimplementedError();
}

class _FakeRetention implements RetentionApiService {
  String? holderId;
  String? token;

  @override
  Future<Map<String, dynamic>> linkCard({
    required String holderId,
    required String authenticationToken,
  }) async {
    this.holderId = holderId;
    token = authenticationToken;
    return {'linked': true};
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => throw UnimplementedError();
}

void main() {
  late _MockReservations reservations;
  late _MockReviews reviews;

  setUp(() {
    reservations = _MockReservations();
    reviews = _MockReviews();
    when(() => reservations.getAll()).thenAnswer((_) async => <dynamic>[]);
    when(() => reviews.getAll()).thenAnswer((_) async => <dynamic>[]);
  });

  Future<void> pump(
    WidgetTester tester,
    UserProfileResponseDto user, {
    ProfileApiService? profile,
    RetentionApiService? retention,
  }) async {
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          authNotifierProvider.overrideWith(
            (ref) => _TestAuthNotifier(
              AuthState(status: AuthStatus.authenticated, user: user),
            ),
          ),
          reservationApiServiceProvider.overrideWithValue(reservations),
          reviewApiServiceProvider.overrideWithValue(reviews),
          userApiServiceProvider.overrideWithValue(_FakeUsers()),
          if (profile != null)
            profileApiServiceProvider.overrideWithValue(profile),
          if (retention != null)
            retentionApiServiceProvider.overrideWithValue(retention),
        ],
        child: const MaterialApp(home: ProfileScreen()),
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('shows a locked birthday and links a stamp card', (tester) async {
    const user = UserProfileResponseDto(
      id: 'user-1',
      name: 'Ada',
      username: 'ada',
      email: 'ada@example.com',
      userType: 'customer',
      birthday: BirthdayDto(month: 5, day: 1),
      birthdayEditable: false,
    );
    final retention = _FakeRetention();
    await pump(tester, user, retention: retention);

    expect(find.text('Birthday: 5/1'), findsOneWidget);
    expect(find.byKey(const Key('birthday-cooldown')), findsOneWidget);

    await tester.enterText(find.byKey(const Key('link-holder-id')), 'holder-1');
    await tester.enterText(find.byKey(const Key('link-auth-token')), 'secret');
    await tester.ensureVisible(find.byKey(const Key('link-card-submit')));
    await tester.tap(find.byKey(const Key('link-card-submit')));
    await tester.pumpAndSettle();
    expect(retention.holderId, 'holder-1');
    expect(retention.token, 'secret');
    expect(find.text('Card linked'), findsOneWidget);

    await tester.tap(find.byIcon(Icons.edit));
    await tester.pumpAndSettle();
    final month = tester.widget<TextField>(
      find.byKey(const Key('profile-birthday-month')),
    );
    expect(month.enabled, isFalse);
  });

  testWidgets('shows the cooldown error when a birthday update is rejected', (
    tester,
  ) async {
    const user = UserProfileResponseDto(
      id: 'user-1',
      name: 'Ada',
      username: 'ada',
      email: 'ada@example.com',
      userType: 'customer',
    );
    final profile = _FakeProfile()
      ..error = Exception('Birthday can be changed once per year');
    await pump(tester, user, profile: profile);

    await tester.tap(find.byIcon(Icons.edit));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('profile-birthday-month')),
      '6',
    );
    await tester.enterText(find.byKey(const Key('profile-birthday-day')), '2');
    await tester.tap(find.text('Save Changes'));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('birthday-error')), findsOneWidget);
    expect(find.textContaining('once per year'), findsWidgets);
  });
}
