// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'birthday_dto.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

_$BirthdayDtoImpl _$$BirthdayDtoImplFromJson(Map<String, dynamic> json) =>
    _$BirthdayDtoImpl(
      month: (json['month'] as num).toInt(),
      day: (json['day'] as num).toInt(),
      year: (json['year'] as num?)?.toInt(),
    );

Map<String, dynamic> _$$BirthdayDtoImplToJson(_$BirthdayDtoImpl instance) =>
    <String, dynamic>{
      'month': instance.month,
      'day': instance.day,
      'year': instance.year,
    };
