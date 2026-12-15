import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/auth/user_permissions.dart';
import '../../../core/utils/api_error.dart';
import '../../../data/services/retention_api_service.dart';

class CampaignCompose extends ConsumerStatefulWidget {
  const CampaignCompose({super.key});

  @override
  ConsumerState<CampaignCompose> createState() => _CampaignComposeState();
}

class _CampaignComposeState extends ConsumerState<CampaignCompose> {
  final _messageController = TextEditingController();
  String? _shopId;
  String? _error;
  String? _sent;

  @override
  void dispose() {
    _messageController.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final permissions = ref.read(userPermissionsProvider).valueOrNull;
    final shops = permissions?.ownedShopIds ?? const <String>[];
    final shopId = _shopId ?? (shops.isEmpty ? '' : shops.first);
    if (shopId.isEmpty) {
      setState(() => _error = 'Choose a shop');
      return;
    }
    setState(() {
      _error = null;
      _sent = null;
    });
    try {
      final result = await ref
          .read(retentionApiServiceProvider)
          .sendCampaign(shopId, message: _messageController.text.trim());
      if (mounted) {
        setState(
          () => _sent = 'Sent to ${result['notifiedUsers'] ?? 0} regulars',
        );
      }
    } catch (e) {
      if (mounted) setState(() => _error = formatApiError(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final permissions = ref.watch(userPermissionsProvider).valueOrNull;
    if (permissions == null || !permissions.isShopOwner) {
      return const SizedBox.shrink();
    }
    if (!permissions.canUseFeature(SubscriptionFeature.stampLoyalty)) {
      return const Padding(
        padding: EdgeInsets.fromLTRB(16, 12, 16, 0),
        child: Text(
          'Stamp loyalty is required to message regulars.',
          key: Key('campaign-upgrade'),
        ),
      );
    }

    final shops = permissions.ownedShopIds;
    final selected = _shopId ?? (shops.isEmpty ? null : shops.first);

    return Padding(
      key: const Key('campaign-compose'),
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            'Message regulars',
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: 8),
          DropdownButtonFormField<String>(
            key: const Key('campaign-shop'),
            value: selected,
            items: [
              for (final id in shops)
                DropdownMenuItem(value: id, child: Text(id)),
            ],
            onChanged: (value) => setState(() => _shopId = value),
            decoration: const InputDecoration(labelText: 'Shop'),
          ),
          const SizedBox(height: 8),
          TextField(
            key: const Key('campaign-message'),
            controller: _messageController,
            decoration: const InputDecoration(labelText: 'Message'),
          ),
          const SizedBox(height: 8),
          FilledButton(
            key: const Key('campaign-send'),
            onPressed: _send,
            child: const Text('Send'),
          ),
          if (_sent != null) Text(_sent!, key: const Key('campaign-sent')),
          if (_error != null)
            Text(
              _error!,
              key: const Key('campaign-error'),
              style: const TextStyle(color: Colors.red),
            ),
        ],
      ),
    );
  }
}
