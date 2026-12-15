import 'dart:async';

import 'package:coffeeshop_mobile/core/push/push_gateway.dart';
import 'package:coffeeshop_mobile/data/services/notification_api_service.dart';
import 'package:coffeeshop_mobile/features/notifications/notification_inbox.dart';
import 'package:coffeeshop_mobile/features/notifications/push_registration.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

class _FakeNotifications implements NotificationApiService {
  _FakeNotifications(this.items);

  List<AppNotification> items;
  final List<String> read = [];
  final List<String> tokens = [];
  final List<String> unregistered = [];

  @override
  Future<({List<AppNotification> notifications, int unreadCount})>
  list() async {
    final unread = items.where((item) => !item.read).length;
    return (notifications: items, unreadCount: unread);
  }

  @override
  Future<void> markRead(String id) async {
    read.add(id);
    items = [
      for (final item in items)
        if (item.id == id)
          AppNotification(
            id: item.id,
            type: item.type,
            title: item.title,
            body: item.body,
            deepLink: item.deepLink,
            read: true,
            createdAt: item.createdAt,
          )
        else
          item,
    ];
  }

  @override
  Future<void> registerDevice({
    required String deviceId,
    required String token,
    required String platform,
  }) async {
    tokens.add(token);
  }

  @override
  Future<void> unregisterDevice(String deviceId) async {
    unregistered.add(deviceId);
  }

  @override
  Future<void> markAllRead() async {}

  @override
  Future<int> unreadCount() async => items.where((item) => !item.read).length;
}

class _FakeGateway implements PushGateway {
  final refresh = StreamController<String>.broadcast();
  final opens = StreamController<String>.broadcast();

  @override
  Future<bool> requestPermission() async => true;

  @override
  Future<String?> currentToken() async => 'tok-1';

  @override
  Stream<String> get tokenRefresh => refresh.stream;

  @override
  Stream<String> get openedDeepLinks => opens.stream;
}

void main() {
  const item = AppNotification(
    id: 'n1',
    type: 'CAMPAIGN',
    title: 'Pasta night',
    body: 'Tonight only',
    deepLink: '/shops/shop-1',
    read: false,
    createdAt: '2026-12-02T10:00:00Z',
  );

  testWidgets('lists notifications and opens the deep link when tapped', (
    tester,
  ) async {
    final api = _FakeNotifications([item]);
    final opened = <String>[];
    await tester.pumpWidget(
      ProviderScope(
        overrides: [notificationApiServiceProvider.overrideWithValue(api)],
        child: MaterialApp(
          home: Scaffold(body: NotificationInbox(onOpen: opened.add)),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('1'), findsOneWidget);
    expect(find.text('Pasta night'), findsOneWidget);
    await tester.tap(find.text('Pasta night'));
    await tester.pumpAndSettle();
    expect(api.read, ['n1']);
    expect(opened, ['/shops/shop-1']);
  });

  testWidgets('registers a push token and unregisters when disposed', (
    tester,
  ) async {
    final api = _FakeNotifications(const []);
    final gateway = _FakeGateway();
    final opened = <String>[];
    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          notificationApiServiceProvider.overrideWithValue(api),
          pushGatewayProvider.overrideWithValue(gateway),
        ],
        child: MaterialApp(home: PushRegistration(onOpen: opened.add)),
      ),
    );
    await tester.pumpAndSettle();
    expect(api.tokens, ['tok-1']);

    gateway.opens.add('/shops/shop-1');
    await tester.pump();
    expect(opened, ['/shops/shop-1']);

    await tester.pumpWidget(const SizedBox.shrink());
    expect(api.unregistered, ['device']);
    await gateway.refresh.close();
    await gateway.opens.close();
  });
}
