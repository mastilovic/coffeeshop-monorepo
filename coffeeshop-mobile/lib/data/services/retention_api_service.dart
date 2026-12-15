import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/network/dio_client.dart';

final retentionApiServiceProvider = Provider<RetentionApiService>((ref) {
  return RetentionApiService(dioClient: ref.watch(dioClientProvider));
});

class RetentionApiService {
  RetentionApiService({required DioClient dioClient}) : _dioClient = dioClient;

  final DioClient _dioClient;

  Future<Map<String, dynamic>> sendCampaign(
    String shopId, {
    required String message,
    String? perkTitle,
    String? expiresAt,
  }) async {
    final response = await _dioClient.post<Map<String, dynamic>>(
      '/api/v2/shop/$shopId/retention/campaigns',
      data: {
        'message': message,
        if (perkTitle != null && perkTitle.isNotEmpty) 'perkTitle': perkTitle,
        if (expiresAt != null && expiresAt.isNotEmpty) 'expiresAt': expiresAt,
      },
    );
    return response.data ?? {};
  }

  Future<Map<String, dynamic>> redeemOffer(
    String shopId,
    String offerId,
  ) async {
    final response = await _dioClient.post<Map<String, dynamic>>(
      '/api/v2/shop/$shopId/retention/offers/$offerId/redeem',
    );
    return response.data ?? {};
  }

  Future<Map<String, dynamic>> linkCard({
    required String holderId,
    required String authenticationToken,
  }) async {
    final response = await _dioClient.post<Map<String, dynamic>>(
      '/api/v2/stamp/link',
      data: {'holderId': holderId, 'authenticationToken': authenticationToken},
    );
    return response.data ?? {};
  }
}
