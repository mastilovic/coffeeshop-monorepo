import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/utils/api_error.dart';
import '../../../data/services/retention_api_service.dart';
import '../../../data/services/stamp_api_service.dart';

class StampCounterTab extends ConsumerStatefulWidget {
  const StampCounterTab({super.key, required this.shopId});

  final String shopId;

  @override
  ConsumerState<StampCounterTab> createState() => _StampCounterTabState();
}

class _StampCounterTabState extends ConsumerState<StampCounterTab> {
  final _serialController = TextEditingController();
  final _offerController = TextEditingController();
  bool _busy = false;
  String? _message;
  String? _error;

  @override
  void dispose() {
    _serialController.dispose();
    _offerController.dispose();
    super.dispose();
  }

  Future<void> _stamp() async {
    final serial = _serialController.text.trim();
    if (serial.isEmpty) {
      setState(() => _error = 'Enter a card serial');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
      _message = null;
    });
    try {
      await ref.read(stampApiServiceProvider).stamp(widget.shopId, serial);
      if (mounted) {
        setState(() => _message = 'Stamp added');
      }
    } catch (e) {
      if (mounted) {
        setState(() => _error = formatApiError(e));
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _redeem() async {
    final serial = _serialController.text.trim();
    if (serial.isEmpty) {
      setState(() => _error = 'Enter a card serial');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
      _message = null;
    });
    try {
      await ref.read(stampApiServiceProvider).redeem(widget.shopId, serial);
      if (mounted) {
        setState(() => _message = 'Redeemed');
      }
    } catch (e) {
      if (mounted) {
        setState(() => _error = formatApiError(e));
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _redeemOffer() async {
    final offerId = _offerController.text.trim();
    if (offerId.isEmpty) {
      setState(() => _error = 'Enter an offer id');
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
      _message = null;
    });
    try {
      await ref
          .read(retentionApiServiceProvider)
          .redeemOffer(widget.shopId, offerId);
      if (mounted) setState(() => _message = 'Offer redeemed');
    } catch (e) {
      if (mounted) setState(() => _error = formatApiError(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _scanStub() async {
    final result = await showDialog<String>(
      context: context,
      builder: (context) {
        final controller = TextEditingController();
        return AlertDialog(
          title: const Text('Enter scanned serial'),
          content: TextField(controller: controller, autofocus: true),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(context, controller.text.trim()),
              child: const Text('Use'),
            ),
          ],
        );
      },
    );
    if (result != null && result.isNotEmpty) {
      setState(() => _serialController.text = result);
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        TextField(
          key: const Key('stamp-serial'),
          controller: _serialController,
          decoration: const InputDecoration(labelText: 'Card serial'),
        ),
        const SizedBox(height: 8),
        OutlinedButton(
          key: const Key('stamp-scan'),
          onPressed: _busy ? null : _scanStub,
          child: const Text('Scan'),
        ),
        const SizedBox(height: 8),
        Row(
          children: [
            Expanded(
              child: FilledButton(
                key: const Key('stamp-btn'),
                onPressed: _busy ? null : _stamp,
                child: const Text('Stamp'),
              ),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: FilledButton.tonal(
                key: const Key('redeem-btn'),
                onPressed: _busy ? null : _redeem,
                child: const Text('Redeem'),
              ),
            ),
          ],
        ),
        if (_message != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(_message!, key: const Key('stamp-counter-message')),
          ),
        if (_error != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(
              _error!,
              key: const Key('stamp-counter-error'),
              style: const TextStyle(color: Colors.red),
            ),
          ),
        const SizedBox(height: 24),
        TextField(
          key: const Key('offer-id-input'),
          controller: _offerController,
          decoration: const InputDecoration(labelText: 'Retention offer id'),
        ),
        const SizedBox(height: 8),
        FilledButton(
          key: const Key('redeem-offer-btn'),
          onPressed: _busy ? null : _redeemOffer,
          child: const Text('Redeem offer'),
        ),
      ],
    );
  }
}
