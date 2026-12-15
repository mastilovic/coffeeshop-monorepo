import 'package:coffeeshop_mobile/core/network/api_exception.dart';
import 'package:coffeeshop_mobile/data/models/dashboard_analytics_response.dart';
import 'package:coffeeshop_mobile/data/services/retention_api_service.dart';
import 'package:coffeeshop_mobile/features/dashboard/widgets/analytics_section.dart';
import 'package:coffeeshop_mobile/features/dashboard/widgets/campaign_compose.dart';
import 'package:coffeeshop_mobile/features/shop_details/tabs/stamp_counter_tab.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'gated_ui_test_helpers.dart';

class _FakeRetention implements RetentionApiService {
  String? shopId;
  String? message;
  String? offerId;
  Object? redeemError;

  @override
  Future<Map<String, dynamic>> sendCampaign(
    String shopId, {
    required String message,
    String? perkTitle,
    String? expiresAt,
  }) async {
    this.shopId = shopId;
    this.message = message;
    return {'notifiedUsers': 2, 'offersCreated': 0};
  }

  @override
  Future<Map<String, dynamic>> redeemOffer(
    String shopId,
    String offerId,
  ) async {
    if (redeemError != null) throw redeemError!;
    this.offerId = offerId;
    return {'status': 'REDEEMED'};
  }

  @override
  Future<Map<String, dynamic>> linkCard({
    required String holderId,
    required String authenticationToken,
  }) async => {'linked': true};
}

void main() {
  testWidgets('shows the quiet Tuesday morning slot', (tester) async {
    const quiet = DashboardAnalyticsResponse(
      aggregate: DashboardAnalyticsAggregate(shopCount: 1),
      shops: [
        DashboardShopAnalytics(
          shopId: 'shop-1',
          shopName: 'Bean There',
          quietPeriods: QuietPeriodSummary(
            totalEvents: 25,
            insufficientData: false,
            quietest: [
              QuietSlot(weekday: 'Tuesday', daypart: 'morning', count: 1),
            ],
          ),
        ),
      ],
    );

    await tester.pumpWidget(
      buildGatedHarness(
        permissions: proOwnerPermissions(),
        overrides: [
          dashboardAnalyticsProvider.overrideWith((ref) async => quiet),
        ],
        child: const AnalyticsSection(),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('quiet-slot')), findsOneWidget);
    expect(find.text('Tuesday morning'), findsOneWidget);
  });

  testWidgets('hides campaign compose without stamp loyalty', (tester) async {
    await tester.pumpWidget(
      buildGatedHarness(
        permissions: growthOwnerPermissions(),
        child: const CampaignCompose(),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('campaign-upgrade')), findsOneWidget);
  });

  testWidgets('sends a campaign when stamp loyalty is enabled', (tester) async {
    final retention = _FakeRetention();
    await tester.pumpWidget(
      buildGatedHarness(
        permissions: proOwnerPermissions(),
        overrides: [retentionApiServiceProvider.overrideWithValue(retention)],
        child: const CampaignCompose(),
      ),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('campaign-message')),
      'Pasta night. Tonight only.',
    );
    await tester.tap(find.byKey(const Key('campaign-send')));
    await tester.pumpAndSettle();
    expect(retention.shopId, 'shop-1');
    expect(retention.message, 'Pasta night. Tonight only.');
    expect(find.byKey(const Key('campaign-sent')), findsOneWidget);
  });

  testWidgets('staff can redeem a retention offer and see an expiry error', (
    tester,
  ) async {
    final retention = _FakeRetention();
    await tester.pumpWidget(
      buildGatedHarness(
        permissions: proOwnerPermissions(),
        overrides: [retentionApiServiceProvider.overrideWithValue(retention)],
        child: const StampCounterTab(shopId: 'shop-1'),
      ),
    );
    await tester.enterText(find.byKey(const Key('offer-id-input')), 'offer-1');
    await tester.tap(find.byKey(const Key('redeem-offer-btn')));
    await tester.pumpAndSettle();
    expect(retention.offerId, 'offer-1');
    expect(find.text('Offer redeemed'), findsOneWidget);

    retention.redeemError = const ApiException.validationException(
      message: 'Offer is expired',
      errors: null,
    );
    await tester.tap(find.byKey(const Key('redeem-offer-btn')));
    await tester.pumpAndSettle();
    expect(find.text('Offer is expired'), findsOneWidget);
  });
}
