import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/dio_client.dart';

final stampApiServiceProvider = Provider<StampApiService>((ref) {
  return StampApiService(dioClient: ref.watch(dioClientProvider));
});

class StampApiService {
  StampApiService({required DioClient dioClient}) : _dioClient = dioClient;
  final DioClient _dioClient;

  Future<Map<String, dynamic>> getProgram(String shopId) async {
    final response =
        await _dioClient.get<Map<String, dynamic>>('/api/v2/shop/$shopId/stamp-program');
    return response.data!;
  }

  Future<Map<String, dynamic>> updateProgram(
    String shopId, {
    required int stampsRequired,
    required bool active,
  }) async {
    final response = await _dioClient.put<Map<String, dynamic>>(
      '/api/v2/shop/$shopId/stamp-program',
      data: {'stampsRequired': stampsRequired, 'active': active},
    );
    return response.data!;
  }

  Future<Map<String, dynamic>> stamp(String shopId, String serial) async {
    final response = await _dioClient.post<Map<String, dynamic>>(
      '/api/v2/shop/$shopId/stamp/stamp',
      data: {'serial': serial},
    );
    return response.data!;
  }

  Future<Map<String, dynamic>> redeem(String shopId, String serial) async {
    final response = await _dioClient.post<Map<String, dynamic>>(
      '/api/v2/shop/$shopId/stamp/redeem',
      data: {'serial': serial},
    );
    return response.data!;
  }

  Future<List<dynamic>> getActivity(String shopId) async {
    final response =
        await _dioClient.get<List<dynamic>>('/api/v2/shop/$shopId/stamp/activity');
    return response.data ?? [];
  }
}
