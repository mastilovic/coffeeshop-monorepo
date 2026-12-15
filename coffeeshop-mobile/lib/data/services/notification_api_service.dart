import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/dio_client.dart';

final notificationApiServiceProvider = Provider<NotificationApiService>((ref) {
  return NotificationApiService(dioClient: ref.watch(dioClientProvider));
});

class AppNotification {
  const AppNotification({
    required this.id,
    required this.type,
    required this.title,
    required this.body,
    required this.read,
    required this.createdAt,
    this.deepLink,
  });

  final String id;
  final String type;
  final String title;
  final String body;
  final String? deepLink;
  final bool read;
  final String createdAt;

  factory AppNotification.fromJson(Map<String, dynamic> json) {
    return AppNotification(
      id: json['id'] as String,
      type: json['type'] as String? ?? '',
      title: json['title'] as String? ?? '',
      body: json['body'] as String? ?? '',
      deepLink: json['deepLink'] as String?,
      read: json['read'] as bool? ?? false,
      createdAt: json['createdAt'] as String? ?? '',
    );
  }
}

class NotificationApiService {
  NotificationApiService({required DioClient dioClient})
    : _dioClient = dioClient;

  final DioClient _dioClient;

  Future<({List<AppNotification> notifications, int unreadCount})>
  list() async {
    final response = await _dioClient.get<Map<String, dynamic>>(
      '/api/v2/notifications',
    );
    final data = response.data ?? {};
    final rows = (data['notifications'] as List<dynamic>? ?? [])
        .map((row) => AppNotification.fromJson(row as Map<String, dynamic>))
        .toList();
    return (notifications: rows, unreadCount: data['unreadCount'] as int? ?? 0);
  }

  Future<int> unreadCount() async {
    final response = await _dioClient.get<Map<String, dynamic>>(
      '/api/v2/notifications/unread-count',
    );
    return response.data?['unreadCount'] as int? ?? 0;
  }

  Future<void> markRead(String id) async {
    await _dioClient.post<void>('/api/v2/notifications/$id/read');
  }

  Future<void> markAllRead() async {
    await _dioClient.post<void>('/api/v2/notifications/read-all');
  }

  Future<void> registerDevice({
    required String deviceId,
    required String token,
    required String platform,
  }) async {
    await _dioClient.post<void>(
      '/api/v2/notifications/devices',
      data: {'deviceId': deviceId, 'token': token, 'platform': platform},
    );
  }

  Future<void> unregisterDevice(String deviceId) async {
    await _dioClient.delete<void>('/api/v2/notifications/devices/$deviceId');
  }
}
