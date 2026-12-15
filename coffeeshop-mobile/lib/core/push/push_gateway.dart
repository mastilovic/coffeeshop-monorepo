import 'package:flutter_riverpod/flutter_riverpod.dart';

abstract class PushGateway {
  Future<bool> requestPermission();
  Future<String?> currentToken();
  Stream<String> get tokenRefresh;
  Stream<String> get openedDeepLinks;
}

class NoopPushGateway implements PushGateway {
  @override
  Future<bool> requestPermission() async => false;

  @override
  Future<String?> currentToken() async => null;

  @override
  Stream<String> get tokenRefresh => const Stream.empty();

  @override
  Stream<String> get openedDeepLinks => const Stream.empty();
}

final pushGatewayProvider = Provider<PushGateway>((ref) => NoopPushGateway());
