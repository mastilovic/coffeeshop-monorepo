import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/push/push_gateway.dart';
import '../../data/services/notification_api_service.dart';

class PushRegistration extends ConsumerStatefulWidget {
  const PushRegistration({
    super.key,
    this.deviceId = 'device',
    this.platform = 'ios',
    this.onOpen,
  });

  final String deviceId;
  final String platform;
  final void Function(String deepLink)? onOpen;

  @override
  ConsumerState<PushRegistration> createState() => _PushRegistrationState();
}

class _PushRegistrationState extends ConsumerState<PushRegistration> {
  StreamSubscription<String>? _refreshSub;
  StreamSubscription<String>? _openSub;
  NotificationApiService? _api;
  String? _registeredToken;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _start());
  }

  Future<void> _start() async {
    final gateway = ref.read(pushGatewayProvider);
    final api = ref.read(notificationApiServiceProvider);
    _api = api;
    final allowed = await gateway.requestPermission();
    if (!allowed || !mounted) return;
    final token = await gateway.currentToken();
    if (token != null && token.isNotEmpty) {
      await api.registerDevice(
        deviceId: widget.deviceId,
        token: token,
        platform: widget.platform,
      );
      _registeredToken = token;
    }
    _refreshSub = gateway.tokenRefresh.listen((next) async {
      await api.registerDevice(
        deviceId: widget.deviceId,
        token: next,
        platform: widget.platform,
      );
      _registeredToken = next;
    });
    _openSub = gateway.openedDeepLinks.listen((link) {
      widget.onOpen?.call(link);
    });
  }

  @override
  void dispose() {
    _refreshSub?.cancel();
    _openSub?.cancel();
    final token = _registeredToken;
    final api = _api;
    if (api != null && token != null) {
      api.unregisterDevice(widget.deviceId);
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => const SizedBox.shrink();
}
