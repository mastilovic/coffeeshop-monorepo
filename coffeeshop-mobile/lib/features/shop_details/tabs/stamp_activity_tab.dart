import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/utils/api_error.dart';
import '../../../data/services/stamp_api_service.dart';

class StampActivityTab extends ConsumerStatefulWidget {
  const StampActivityTab({super.key, required this.shopId});

  final String shopId;

  @override
  ConsumerState<StampActivityTab> createState() => _StampActivityTabState();
}

class _StampActivityTabState extends ConsumerState<StampActivityTab> {
  bool _loading = true;
  String? _error;
  List<dynamic> _events = [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final events =
          await ref.read(stampApiServiceProvider).getActivity(widget.shopId);
      if (mounted) {
        setState(() {
          _events = events;
          _loading = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() {
          _error = formatApiError(e);
          _loading = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_error != null) {
      return Center(child: Text(_error!, key: const Key('stamp-activity-error')));
    }
    if (_events.isEmpty) {
      return const Center(child: Text('No stamp activity yet'));
    }
    return ListView.builder(
      key: const Key('stamp-activity-list'),
      itemCount: _events.length,
      itemBuilder: (context, index) {
        final event = _events[index] as Map<String, dynamic>;
        final type = '${event['eventType'] ?? ''}';
        final cardId = '${event['stampCardId'] ?? ''}';
        final createdAt = '${event['createdAt'] ?? ''}';
        return ListTile(
          title: Text('$type · $cardId'),
          subtitle: Text(createdAt),
        );
      },
    );
  }
}
