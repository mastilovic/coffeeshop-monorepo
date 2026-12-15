import 'package:freezed_annotation/freezed_annotation.dart';

part 'birthday_dto.freezed.dart';
part 'birthday_dto.g.dart';

@freezed
class BirthdayDto with _$BirthdayDto {
  const factory BirthdayDto({
    required int month,
    required int day,
    int? year,
  }) = _BirthdayDto;

  factory BirthdayDto.fromJson(Map<String, dynamic> json) =>
      _$BirthdayDtoFromJson(json);
}
