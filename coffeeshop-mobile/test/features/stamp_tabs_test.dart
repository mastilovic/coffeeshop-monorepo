import 'package:coffeeshop_mobile/core/network/api_exception.dart';
import 'package:coffeeshop_mobile/data/services/stamp_api_service.dart';
import 'package:coffeeshop_mobile/features/shop_details/tabs/stamp_activity_tab.dart';
import 'package:coffeeshop_mobile/features/shop_details/tabs/stamp_counter_tab.dart';
import 'package:coffeeshop_mobile/features/shop_details/tabs/stamp_program_tab.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'gated_ui_test_helpers.dart';

class _FakeStampApi implements StampApiService {
  Map<String, dynamic>? lastProgramUpdate;
  String? lastStampSerial;
  String? lastRedeemSerial;
  bool failUnauthorized = false;
  List<dynamic> activity = const [];

  @override
  Future<Map<String, dynamic>> getProgram(String shopId) async =>
      {'stampsRequired': 8, 'active': true};

  @override
  Future<Map<String, dynamic>> updateProgram(
    String shopId, {
    required int stampsRequired,
    required bool active,
  }) async {
    lastProgramUpdate = {'stampsRequired': stampsRequired, 'active': active};
    return lastProgramUpdate!;
  }

  @override
  Future<Map<String, dynamic>> stamp(String shopId, String serial) async {
    if (failUnauthorized) {
      throw const ApiException.unauthorizedException(message: 'unauthorized');
    }
    lastStampSerial = serial;
    return {'stampsCount': 1};
  }

  @override
  Future<Map<String, dynamic>> redeem(String shopId, String serial) async {
    if (failUnauthorized) {
      throw const ApiException.unauthorizedException(message: 'unauthorized');
    }
    lastRedeemSerial = serial;
    return {'ok': true};
  }

  @override
  Future<List<dynamic>> getActivity(String shopId) async => activity;
}

void main() {
  testWidgets('stamp program save success and invalid stampsRequired', (tester) async {
    final fake = _FakeStampApi();
    await tester.pumpWidget(
      buildGatedHarness(
        permissions: proOwnerPermissions(),
        overrides: [
          stampApiServiceProvider.overrideWithValue(fake),
        ],
        child: const StampProgramTab(shopId: 'shop-1'),
      ),
    );
    await tester.pumpAndSettle();

    await tester.enterText(find.byKey(const Key('stamps-required')), '5');
    await tester.tap(find.byKey(const Key('save-stamp-program')));
    await tester.pumpAndSettle();
    expect(fake.lastProgramUpdate?['stampsRequired'], 5);
    expect(find.byKey(const Key('stamp-program-saved')), findsOneWidget);

    await tester.enterText(find.byKey(const Key('stamps-required')), '1');
    await tester.tap(find.byKey(const Key('save-stamp-program')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('stamp-program-error')), findsOneWidget);
    expect(fake.lastProgramUpdate?['stampsRequired'], 5);
  });

  testWidgets('stamp counter stamp redeem and unauthorized', (tester) async {
    final fake = _FakeStampApi();
    await tester.pumpWidget(
      buildGatedHarness(
        permissions: proOwnerPermissions(),
        overrides: [
          stampApiServiceProvider.overrideWithValue(fake),
        ],
        child: const StampCounterTab(shopId: 'shop-1'),
      ),
    );
    await tester.pumpAndSettle();

    await tester.enterText(find.byKey(const Key('stamp-serial')), 'serial-1');
    await tester.tap(find.byKey(const Key('stamp-btn')));
    await tester.pumpAndSettle();
    expect(fake.lastStampSerial, 'serial-1');
    expect(find.byKey(const Key('stamp-counter-message')), findsOneWidget);

    await tester.tap(find.byKey(const Key('redeem-btn')));
    await tester.pumpAndSettle();
    expect(fake.lastRedeemSerial, 'serial-1');

    fake.failUnauthorized = true;
    await tester.tap(find.byKey(const Key('stamp-btn')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('stamp-counter-error')), findsOneWidget);
  });

  testWidgets('stamp activity renders events', (tester) async {
    final fake = _FakeStampApi()
      ..activity = [
        {
          'eventType': 'STAMP',
          'stampCardId': 'card-1',
          'createdAt': '2026-01-01T10:00:00Z',
        },
        {
          'eventType': 'REDEEM',
          'stampCardId': 'card-1',
          'createdAt': '2026-01-01T11:00:00Z',
        },
      ];
    await tester.pumpWidget(
      buildGatedHarness(
        permissions: proOwnerPermissions(),
        overrides: [
          stampApiServiceProvider.overrideWithValue(fake),
        ],
        child: const StampActivityTab(shopId: 'shop-1'),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('stamp-activity-list')), findsOneWidget);
    expect(find.textContaining('STAMP'), findsOneWidget);
    expect(find.textContaining('REDEEM'), findsOneWidget);
  });
}
