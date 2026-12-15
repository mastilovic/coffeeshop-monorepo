import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../data/services/notification_api_service.dart';

class NotificationInbox extends ConsumerStatefulWidget {
  const NotificationInbox({super.key, this.onOpen});

  final void Function(String deepLink)? onOpen;

  @override
  ConsumerState<NotificationInbox> createState() => _NotificationInboxState();
}

class _NotificationInboxState extends ConsumerState<NotificationInbox> {
  List<AppNotification> _items = const [];
  int _unread = 0;
  String? _error;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  Future<void> _load() async {
    try {
      final page = await ref.read(notificationApiServiceProvider).list();
      if (!mounted) return;
      setState(() {
        _items = page.notifications;
        _unread = page.unreadCount;
        _error = null;
      });
    } catch (e) {
      if (mounted) setState(() => _error = '$e');
    }
  }

  Future<void> _open(AppNotification item) async {
    await ref.read(notificationApiServiceProvider).markRead(item.id);
    if (item.deepLink != null) {
      widget.onOpen?.call(item.deepLink!);
    }
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      key: const Key('notification-list'),
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('$_unread', key: const Key('notification-badge')),
        if (_error != null) Text(_error!),
        if (_items.isEmpty)
          const Text('No notifications yet.')
        else
          for (final item in _items)
            ListTile(
              key: Key('notification-${item.id}'),
              title: Text(item.title),
              subtitle: Text(item.body),
              onTap: () => _open(item),
            ),
      ],
    );
  }
}
