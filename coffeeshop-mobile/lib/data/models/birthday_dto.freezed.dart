// coverage:ignore-file
// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint
// ignore_for_file: unused_element, deprecated_member_use, deprecated_member_use_from_same_package, use_function_type_syntax_for_parameters, unnecessary_const, avoid_init_to_null, invalid_override_different_default_values_named, prefer_expression_function_bodies, annotate_overrides, invalid_annotation_target, unnecessary_question_mark

part of 'birthday_dto.dart';

// **************************************************************************
// FreezedGenerator
// **************************************************************************

T _$identity<T>(T value) => value;

final _privateConstructorUsedError = UnsupportedError(
  'It seems like you constructed your class using `MyClass._()`. This constructor is only meant to be used by freezed and you are not supposed to need it nor use it.\nPlease check the documentation here for more information: https://github.com/rrousselGit/freezed#adding-getters-and-methods-to-our-models',
);

BirthdayDto _$BirthdayDtoFromJson(Map<String, dynamic> json) {
  return _BirthdayDto.fromJson(json);
}

/// @nodoc
mixin _$BirthdayDto {
  int get month => throw _privateConstructorUsedError;
  int get day => throw _privateConstructorUsedError;
  int? get year => throw _privateConstructorUsedError;

  /// Serializes this BirthdayDto to a JSON map.
  Map<String, dynamic> toJson() => throw _privateConstructorUsedError;

  /// Create a copy of BirthdayDto
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  $BirthdayDtoCopyWith<BirthdayDto> get copyWith =>
      throw _privateConstructorUsedError;
}

/// @nodoc
abstract class $BirthdayDtoCopyWith<$Res> {
  factory $BirthdayDtoCopyWith(
    BirthdayDto value,
    $Res Function(BirthdayDto) then,
  ) = _$BirthdayDtoCopyWithImpl<$Res, BirthdayDto>;
  @useResult
  $Res call({int month, int day, int? year});
}

/// @nodoc
class _$BirthdayDtoCopyWithImpl<$Res, $Val extends BirthdayDto>
    implements $BirthdayDtoCopyWith<$Res> {
  _$BirthdayDtoCopyWithImpl(this._value, this._then);

  // ignore: unused_field
  final $Val _value;
  // ignore: unused_field
  final $Res Function($Val) _then;

  /// Create a copy of BirthdayDto
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? month = null,
    Object? day = null,
    Object? year = freezed,
  }) {
    return _then(
      _value.copyWith(
            month: null == month
                ? _value.month
                : month // ignore: cast_nullable_to_non_nullable
                      as int,
            day: null == day
                ? _value.day
                : day // ignore: cast_nullable_to_non_nullable
                      as int,
            year: freezed == year
                ? _value.year
                : year // ignore: cast_nullable_to_non_nullable
                      as int?,
          )
          as $Val,
    );
  }
}

/// @nodoc
abstract class _$$BirthdayDtoImplCopyWith<$Res>
    implements $BirthdayDtoCopyWith<$Res> {
  factory _$$BirthdayDtoImplCopyWith(
    _$BirthdayDtoImpl value,
    $Res Function(_$BirthdayDtoImpl) then,
  ) = __$$BirthdayDtoImplCopyWithImpl<$Res>;
  @override
  @useResult
  $Res call({int month, int day, int? year});
}

/// @nodoc
class __$$BirthdayDtoImplCopyWithImpl<$Res>
    extends _$BirthdayDtoCopyWithImpl<$Res, _$BirthdayDtoImpl>
    implements _$$BirthdayDtoImplCopyWith<$Res> {
  __$$BirthdayDtoImplCopyWithImpl(
    _$BirthdayDtoImpl _value,
    $Res Function(_$BirthdayDtoImpl) _then,
  ) : super(_value, _then);

  /// Create a copy of BirthdayDto
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? month = null,
    Object? day = null,
    Object? year = freezed,
  }) {
    return _then(
      _$BirthdayDtoImpl(
        month: null == month
            ? _value.month
            : month // ignore: cast_nullable_to_non_nullable
                  as int,
        day: null == day
            ? _value.day
            : day // ignore: cast_nullable_to_non_nullable
                  as int,
        year: freezed == year
            ? _value.year
            : year // ignore: cast_nullable_to_non_nullable
                  as int?,
      ),
    );
  }
}

/// @nodoc
@JsonSerializable()
class _$BirthdayDtoImpl implements _BirthdayDto {
  const _$BirthdayDtoImpl({required this.month, required this.day, this.year});

  factory _$BirthdayDtoImpl.fromJson(Map<String, dynamic> json) =>
      _$$BirthdayDtoImplFromJson(json);

  @override
  final int month;
  @override
  final int day;
  @override
  final int? year;

  @override
  String toString() {
    return 'BirthdayDto(month: $month, day: $day, year: $year)';
  }

  @override
  bool operator ==(Object other) {
    return identical(this, other) ||
        (other.runtimeType == runtimeType &&
            other is _$BirthdayDtoImpl &&
            (identical(other.month, month) || other.month == month) &&
            (identical(other.day, day) || other.day == day) &&
            (identical(other.year, year) || other.year == year));
  }

  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  int get hashCode => Object.hash(runtimeType, month, day, year);

  /// Create a copy of BirthdayDto
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  @pragma('vm:prefer-inline')
  _$$BirthdayDtoImplCopyWith<_$BirthdayDtoImpl> get copyWith =>
      __$$BirthdayDtoImplCopyWithImpl<_$BirthdayDtoImpl>(this, _$identity);

  @override
  Map<String, dynamic> toJson() {
    return _$$BirthdayDtoImplToJson(this);
  }
}

abstract class _BirthdayDto implements BirthdayDto {
  const factory _BirthdayDto({
    required final int month,
    required final int day,
    final int? year,
  }) = _$BirthdayDtoImpl;

  factory _BirthdayDto.fromJson(Map<String, dynamic> json) =
      _$BirthdayDtoImpl.fromJson;

  @override
  int get month;
  @override
  int get day;
  @override
  int? get year;

  /// Create a copy of BirthdayDto
  /// with the given fields replaced by the non-null parameter values.
  @override
  @JsonKey(includeFromJson: false, includeToJson: false)
  _$$BirthdayDtoImplCopyWith<_$BirthdayDtoImpl> get copyWith =>
      throw _privateConstructorUsedError;
}
