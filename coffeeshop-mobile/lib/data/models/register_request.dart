import 'package:freezed_annotation/freezed_annotation.dart';

import 'birthday_dto.dart';

part 'register_request.freezed.dart';
part 'register_request.g.dart';

@freezed
class RegisterRequest with _$RegisterRequest {
  const factory RegisterRequest({
    required String name,
    required String username,
    required String email,
    required String password,
    required String role,
    // ignore: invalid_annotation_target
    @JsonKey(includeIfNull: false) BirthdayDto? birthday,
  }) = _RegisterRequest;

  factory RegisterRequest.fromJson(Map<String, dynamic> json) =>
      _$RegisterRequestFromJson(json);
}
