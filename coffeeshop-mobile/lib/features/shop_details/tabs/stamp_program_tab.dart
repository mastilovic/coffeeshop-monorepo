import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/utils/api_error.dart';
import '../../../data/services/stamp_api_service.dart';

class StampProgramTab extends ConsumerStatefulWidget {
  const StampProgramTab({super.key, required this.shopId});

  final String shopId;

  @override
  ConsumerState<StampProgramTab> createState() => _StampProgramTabState();
}

class _StampProgramTabState extends ConsumerState<StampProgramTab> {
  final _stampsController = TextEditingController(text: '8');
  bool _active = true;
  bool _loading = true;
  bool _saving = false;
  String? _error;
  String? _message;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _stampsController.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final program =
          await ref.read(stampApiServiceProvider).getProgram(widget.shopId);
      _stampsController.text = '${program['stampsRequired'] ?? 8}';
      _active = program['active'] == true;
    } catch (_) {
      // No program yet — keep defaults.
    } finally {
      if (mounted) {
        setState(() => _loading = false);
      }
    }
  }

  Future<void> _save() async {
    final parsed = int.tryParse(_stampsController.text.trim());
    if (parsed == null || parsed < 2) {
      setState(() => _error = 'Stamps required must be at least 2');
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
      _message = null;
    });
    try {
      await ref.read(stampApiServiceProvider).updateProgram(
            widget.shopId,
            stampsRequired: parsed,
            active: _active,
          );
      if (mounted) {
        setState(() => _message = 'Saved');
      }
    } catch (e) {
      if (mounted) {
        setState(() => _error = formatApiError(e));
      }
    } finally {
      if (mounted) {
        setState(() => _saving = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        TextField(
          key: const Key('stamps-required'),
          controller: _stampsController,
          keyboardType: TextInputType.number,
          decoration: const InputDecoration(labelText: 'Stamps required'),
        ),
        SwitchListTile(
          title: const Text('Active'),
          value: _active,
          onChanged: (v) => setState(() => _active = v),
        ),
        FilledButton(
          key: const Key('save-stamp-program'),
          onPressed: _saving ? null : _save,
          child: Text(_saving ? 'Saving…' : 'Save'),
        ),
        if (_error != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(_error!, key: const Key('stamp-program-error'), style: const TextStyle(color: Colors.red)),
          ),
        if (_message != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Text(_message!, key: const Key('stamp-program-saved')),
          ),
      ],
    );
  }
}
