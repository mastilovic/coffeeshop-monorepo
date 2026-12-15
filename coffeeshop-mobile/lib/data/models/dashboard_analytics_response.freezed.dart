// coverage:ignore-file
// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint
// ignore_for_file: unused_element, deprecated_member_use, deprecated_member_use_from_same_package, use_function_type_syntax_for_parameters, unnecessary_const, avoid_init_to_null, invalid_override_different_default_values_named, prefer_expression_function_bodies, annotate_overrides, invalid_annotation_target, unnecessary_question_mark

part of 'dashboard_analytics_response.dart';

// **************************************************************************
// FreezedGenerator
// **************************************************************************

T _$identity<T>(T value) => value;

final _privateConstructorUsedError = UnsupportedError(
  'It seems like you constructed your class using `MyClass._()`. This constructor is only meant to be used by freezed and you are not supposed to need it nor use it.\nPlease check the documentation here for more information: https://github.com/rrousselGit/freezed#adding-getters-and-methods-to-our-models',
);

DashboardAnalyticsResponse _$DashboardAnalyticsResponseFromJson(
  Map<String, dynamic> json,
) {
  return _DashboardAnalyticsResponse.fromJson(json);
}

/// @nodoc
mixin _$DashboardAnalyticsResponse {
  DashboardAnalyticsAggregate get aggregate =>
      throw _privateConstructorUsedError;
  List<DashboardShopAnalytics> get shops => throw _privateConstructorUsedError;

  /// Serializes this DashboardAnalyticsResponse to a JSON map.
  Map<String, dynamic> toJson() => throw _privateConstructorUsedError;

  /// Create a copy of DashboardAnalyticsResponse
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  $DashboardAnalyticsResponseCopyWith<DashboardAnalyticsResponse>
  get copyWith => throw _privateConstructorUsedError;
}

/// @nodoc
abstract class $DashboardAnalyticsResponseCopyWith<$Res> {
  factory $DashboardAnalyticsResponseCopyWith(
    DashboardAnalyticsResponse value,
    $Res Function(DashboardAnalyticsResponse) then,
  ) =
      _$DashboardAnalyticsResponseCopyWithImpl<
        $Res,
        DashboardAnalyticsResponse
      >;
  @useResult
  $Res call({
    DashboardAnalyticsAggregate aggregate,
    List<DashboardShopAnalytics> shops,
  });

  $DashboardAnalyticsAggregateCopyWith<$Res> get aggregate;
}

/// @nodoc
class _$DashboardAnalyticsResponseCopyWithImpl<
  $Res,
  $Val extends DashboardAnalyticsResponse
>
    implements $DashboardAnalyticsResponseCopyWith<$Res> {
  _$DashboardAnalyticsResponseCopyWithImpl(this._value, this._then);

  // ignore: unused_field
  final $Val _value;
  // ignore: unused_field
  final $Res Function($Val) _then;

  /// Create a copy of DashboardAnalyticsResponse
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({Object? aggregate = null, Object? shops = null}) {
    return _then(
      _value.copyWith(
            aggregate: null == aggregate
                ? _value.aggregate
                : aggregate // ignore: cast_nullable_to_non_nullable
                      as DashboardAnalyticsAggregate,
            shops: null == shops
                ? _value.shops
                : shops // ignore: cast_nullable_to_non_nullable
                      as List<DashboardShopAnalytics>,
          )
          as $Val,
    );
  }

  /// Create a copy of DashboardAnalyticsResponse
  /// with the given fields replaced by the non-null parameter values.
  @override
  @pragma('vm:prefer-inline')
  $DashboardAnalyticsAggregateCopyWith<$Res> get aggregate {
    return $DashboardAnalyticsAggregateCopyWith<$Res>(_value.aggregate, (
      value,
    ) {
      return _then(_value.copyWith(aggregate: value) as $Val);
    });
  }
}

/// @nodoc
abstract class _$$DashboardAnalyticsResponseImplCopyWith<$Res>
    implements $DashboardAnalyticsResponseCopyWith<$Res> {
  factory _$$DashboardAnalyticsResponseImplCopyWith(
    _$DashboardAnalyticsResponseImpl value,
    $Res Function(_$DashboardAnalyticsResponseImpl) then,
  ) = __$$DashboardAnalyticsResponseImplCopyWithImpl<$Res>;
  @override
  @useResult
  $Res call({
    DashboardAnalyticsAggregate aggregate,
    List<DashboardShopAnalytics> shops,
  });

  @override
  $DashboardAnalyticsAggregateCopyWith<$Res> get aggregate;
}

/// @nodoc
class __$$DashboardAnalyticsResponseImplCopyWithImpl<$Res>
    extends
        _$DashboardAnalyticsResponseCopyWithImpl<
          $Res,
          _$DashboardAnalyticsResponseImpl
        >
    implements _$$DashboardAnalyticsResponseImplCopyWith<$Res> {
  __$$DashboardAnalyticsResponseImplCopyWithImpl(
    _$DashboardAnalyticsResponseImpl _value,
    $Res Function(_$DashboardAnalyticsResponseImpl) _then,
  ) : super(_value, _then);

  /// Create a copy of DashboardAnalyticsResponse
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({Object? aggregate = null, Object? shops = null}) {
    return _then(
      _$DashboardAnalyticsResponseImpl(
        aggregate: null == aggregate
            ? _value.aggregate
            : aggregate // ignore: cast_nullable_to_non_nullable
                  as DashboardAnalyticsAggregate,
        shops: null == shops
            ? _value._shops
            : shops // ignore: cast_nullable_to_non_nullable
                  as List<DashboardShopAnalytics>,
      ),
    );
  }
}

/// @nodoc
@JsonSerializable()
class _$DashboardAnalyticsResponseImpl implements _DashboardAnalyticsResponse {
  const _$DashboardAnalyticsResponseImpl({
    required this.aggregate,
    final List<DashboardShopAnalytics> shops = const [],
  }) : _shops = shops;

  factory _$DashboardAnalyticsResponseImpl.fromJson(
    Map<String, dynamic> json,
  ) => _$$DashboardAnalyticsResponseImplFromJson(json);

  @override
  final DashboardAnalyticsAggregate aggregate;
  final List<DashboardShopAnalytics> _shops;
  @override
  @JsonKey()
  List<DashboardShopAnalytics> get shops {
    if (_shops is EqualUnmodifiableListView) return _shops;
    // ignore: implicit_dynamic_type
    return EqualUnmodifiableListView(_shops);
  }

  @override
  String toString() {
    return 'DashboardAnalyticsResponse(aggregate: $aggregate, shops: $shops)';
  }

  @override
  bool operator ==(Object other) {
    return identical(this, other) ||
        (other.runtimeType == runtimeType &&
            other is _$DashboardAnalyticsResponseImpl &&
            (identical(other.aggregate, aggregate) ||
                other.aggregate == aggregate) &&
            const DeepCollectionEquality().equals(other._shops, _shops));
  }

  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  int get hashCode => Object.hash(
    runtimeType,
    aggregate,
    const DeepCollectionEquality().hash(_shops),
  );

  /// Create a copy of DashboardAnalyticsResponse
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  @pragma('vm:prefer-inline')
  _$$DashboardAnalyticsResponseImplCopyWith<_$DashboardAnalyticsResponseImpl>
  get copyWith =>
      __$$DashboardAnalyticsResponseImplCopyWithImpl<
        _$DashboardAnalyticsResponseImpl
      >(this, _$identity);

  @override
  Map<String, dynamic> toJson() {
    return _$$DashboardAnalyticsResponseImplToJson(this);
  }
}

abstract class _DashboardAnalyticsResponse
    implements DashboardAnalyticsResponse {
  const factory _DashboardAnalyticsResponse({
    required final DashboardAnalyticsAggregate aggregate,
    final List<DashboardShopAnalytics> shops,
  }) = _$DashboardAnalyticsResponseImpl;

  factory _DashboardAnalyticsResponse.fromJson(Map<String, dynamic> json) =
      _$DashboardAnalyticsResponseImpl.fromJson;

  @override
  DashboardAnalyticsAggregate get aggregate;
  @override
  List<DashboardShopAnalytics> get shops;

  /// Create a copy of DashboardAnalyticsResponse
  /// with the given fields replaced by the non-null parameter values.
  @override
  @JsonKey(includeFromJson: false, includeToJson: false)
  _$$DashboardAnalyticsResponseImplCopyWith<_$DashboardAnalyticsResponseImpl>
  get copyWith => throw _privateConstructorUsedError;
}

DashboardAnalyticsAggregate _$DashboardAnalyticsAggregateFromJson(
  Map<String, dynamic> json,
) {
  return _DashboardAnalyticsAggregate.fromJson(json);
}

/// @nodoc
mixin _$DashboardAnalyticsAggregate {
  int get shopCount => throw _privateConstructorUsedError;
  int get reservationCount => throw _privateConstructorUsedError;
  int get pendingReservationRequestCount => throw _privateConstructorUsedError;
  int get eventCount => throw _privateConstructorUsedError;
  int get reviewCount => throw _privateConstructorUsedError;
  double? get averageRating => throw _privateConstructorUsedError;
  int get communityPostCount => throw _privateConstructorUsedError;
  int get memberCount => throw _privateConstructorUsedError;
  int get employeeCount => throw _privateConstructorUsedError;
  int get tableCount => throw _privateConstructorUsedError;
  int get menuCount => throw _privateConstructorUsedError;
  QuietPeriodSummary? get quietPeriods => throw _privateConstructorUsedError;

  /// Serializes this DashboardAnalyticsAggregate to a JSON map.
  Map<String, dynamic> toJson() => throw _privateConstructorUsedError;

  /// Create a copy of DashboardAnalyticsAggregate
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  $DashboardAnalyticsAggregateCopyWith<DashboardAnalyticsAggregate>
  get copyWith => throw _privateConstructorUsedError;
}

/// @nodoc
abstract class $DashboardAnalyticsAggregateCopyWith<$Res> {
  factory $DashboardAnalyticsAggregateCopyWith(
    DashboardAnalyticsAggregate value,
    $Res Function(DashboardAnalyticsAggregate) then,
  ) =
      _$DashboardAnalyticsAggregateCopyWithImpl<
        $Res,
        DashboardAnalyticsAggregate
      >;
  @useResult
  $Res call({
    int shopCount,
    int reservationCount,
    int pendingReservationRequestCount,
    int eventCount,
    int reviewCount,
    double? averageRating,
    int communityPostCount,
    int memberCount,
    int employeeCount,
    int tableCount,
    int menuCount,
    QuietPeriodSummary? quietPeriods,
  });

  $QuietPeriodSummaryCopyWith<$Res>? get quietPeriods;
}

/// @nodoc
class _$DashboardAnalyticsAggregateCopyWithImpl<
  $Res,
  $Val extends DashboardAnalyticsAggregate
>
    implements $DashboardAnalyticsAggregateCopyWith<$Res> {
  _$DashboardAnalyticsAggregateCopyWithImpl(this._value, this._then);

  // ignore: unused_field
  final $Val _value;
  // ignore: unused_field
  final $Res Function($Val) _then;

  /// Create a copy of DashboardAnalyticsAggregate
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? shopCount = null,
    Object? reservationCount = null,
    Object? pendingReservationRequestCount = null,
    Object? eventCount = null,
    Object? reviewCount = null,
    Object? averageRating = freezed,
    Object? communityPostCount = null,
    Object? memberCount = null,
    Object? employeeCount = null,
    Object? tableCount = null,
    Object? menuCount = null,
    Object? quietPeriods = freezed,
  }) {
    return _then(
      _value.copyWith(
            shopCount: null == shopCount
                ? _value.shopCount
                : shopCount // ignore: cast_nullable_to_non_nullable
                      as int,
            reservationCount: null == reservationCount
                ? _value.reservationCount
                : reservationCount // ignore: cast_nullable_to_non_nullable
                      as int,
            pendingReservationRequestCount:
                null == pendingReservationRequestCount
                ? _value.pendingReservationRequestCount
                : pendingReservationRequestCount // ignore: cast_nullable_to_non_nullable
                      as int,
            eventCount: null == eventCount
                ? _value.eventCount
                : eventCount // ignore: cast_nullable_to_non_nullable
                      as int,
            reviewCount: null == reviewCount
                ? _value.reviewCount
                : reviewCount // ignore: cast_nullable_to_non_nullable
                      as int,
            averageRating: freezed == averageRating
                ? _value.averageRating
                : averageRating // ignore: cast_nullable_to_non_nullable
                      as double?,
            communityPostCount: null == communityPostCount
                ? _value.communityPostCount
                : communityPostCount // ignore: cast_nullable_to_non_nullable
                      as int,
            memberCount: null == memberCount
                ? _value.memberCount
                : memberCount // ignore: cast_nullable_to_non_nullable
                      as int,
            employeeCount: null == employeeCount
                ? _value.employeeCount
                : employeeCount // ignore: cast_nullable_to_non_nullable
                      as int,
            tableCount: null == tableCount
                ? _value.tableCount
                : tableCount // ignore: cast_nullable_to_non_nullable
                      as int,
            menuCount: null == menuCount
                ? _value.menuCount
                : menuCount // ignore: cast_nullable_to_non_nullable
                      as int,
            quietPeriods: freezed == quietPeriods
                ? _value.quietPeriods
                : quietPeriods // ignore: cast_nullable_to_non_nullable
                      as QuietPeriodSummary?,
          )
          as $Val,
    );
  }

  /// Create a copy of DashboardAnalyticsAggregate
  /// with the given fields replaced by the non-null parameter values.
  @override
  @pragma('vm:prefer-inline')
  $QuietPeriodSummaryCopyWith<$Res>? get quietPeriods {
    if (_value.quietPeriods == null) {
      return null;
    }

    return $QuietPeriodSummaryCopyWith<$Res>(_value.quietPeriods!, (value) {
      return _then(_value.copyWith(quietPeriods: value) as $Val);
    });
  }
}

/// @nodoc
abstract class _$$DashboardAnalyticsAggregateImplCopyWith<$Res>
    implements $DashboardAnalyticsAggregateCopyWith<$Res> {
  factory _$$DashboardAnalyticsAggregateImplCopyWith(
    _$DashboardAnalyticsAggregateImpl value,
    $Res Function(_$DashboardAnalyticsAggregateImpl) then,
  ) = __$$DashboardAnalyticsAggregateImplCopyWithImpl<$Res>;
  @override
  @useResult
  $Res call({
    int shopCount,
    int reservationCount,
    int pendingReservationRequestCount,
    int eventCount,
    int reviewCount,
    double? averageRating,
    int communityPostCount,
    int memberCount,
    int employeeCount,
    int tableCount,
    int menuCount,
    QuietPeriodSummary? quietPeriods,
  });

  @override
  $QuietPeriodSummaryCopyWith<$Res>? get quietPeriods;
}

/// @nodoc
class __$$DashboardAnalyticsAggregateImplCopyWithImpl<$Res>
    extends
        _$DashboardAnalyticsAggregateCopyWithImpl<
          $Res,
          _$DashboardAnalyticsAggregateImpl
        >
    implements _$$DashboardAnalyticsAggregateImplCopyWith<$Res> {
  __$$DashboardAnalyticsAggregateImplCopyWithImpl(
    _$DashboardAnalyticsAggregateImpl _value,
    $Res Function(_$DashboardAnalyticsAggregateImpl) _then,
  ) : super(_value, _then);

  /// Create a copy of DashboardAnalyticsAggregate
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? shopCount = null,
    Object? reservationCount = null,
    Object? pendingReservationRequestCount = null,
    Object? eventCount = null,
    Object? reviewCount = null,
    Object? averageRating = freezed,
    Object? communityPostCount = null,
    Object? memberCount = null,
    Object? employeeCount = null,
    Object? tableCount = null,
    Object? menuCount = null,
    Object? quietPeriods = freezed,
  }) {
    return _then(
      _$DashboardAnalyticsAggregateImpl(
        shopCount: null == shopCount
            ? _value.shopCount
            : shopCount // ignore: cast_nullable_to_non_nullable
                  as int,
        reservationCount: null == reservationCount
            ? _value.reservationCount
            : reservationCount // ignore: cast_nullable_to_non_nullable
                  as int,
        pendingReservationRequestCount: null == pendingReservationRequestCount
            ? _value.pendingReservationRequestCount
            : pendingReservationRequestCount // ignore: cast_nullable_to_non_nullable
                  as int,
        eventCount: null == eventCount
            ? _value.eventCount
            : eventCount // ignore: cast_nullable_to_non_nullable
                  as int,
        reviewCount: null == reviewCount
            ? _value.reviewCount
            : reviewCount // ignore: cast_nullable_to_non_nullable
                  as int,
        averageRating: freezed == averageRating
            ? _value.averageRating
            : averageRating // ignore: cast_nullable_to_non_nullable
                  as double?,
        communityPostCount: null == communityPostCount
            ? _value.communityPostCount
            : communityPostCount // ignore: cast_nullable_to_non_nullable
                  as int,
        memberCount: null == memberCount
            ? _value.memberCount
            : memberCount // ignore: cast_nullable_to_non_nullable
                  as int,
        employeeCount: null == employeeCount
            ? _value.employeeCount
            : employeeCount // ignore: cast_nullable_to_non_nullable
                  as int,
        tableCount: null == tableCount
            ? _value.tableCount
            : tableCount // ignore: cast_nullable_to_non_nullable
                  as int,
        menuCount: null == menuCount
            ? _value.menuCount
            : menuCount // ignore: cast_nullable_to_non_nullable
                  as int,
        quietPeriods: freezed == quietPeriods
            ? _value.quietPeriods
            : quietPeriods // ignore: cast_nullable_to_non_nullable
                  as QuietPeriodSummary?,
      ),
    );
  }
}

/// @nodoc
@JsonSerializable()
class _$DashboardAnalyticsAggregateImpl
    implements _DashboardAnalyticsAggregate {
  const _$DashboardAnalyticsAggregateImpl({
    this.shopCount = 0,
    this.reservationCount = 0,
    this.pendingReservationRequestCount = 0,
    this.eventCount = 0,
    this.reviewCount = 0,
    this.averageRating,
    this.communityPostCount = 0,
    this.memberCount = 0,
    this.employeeCount = 0,
    this.tableCount = 0,
    this.menuCount = 0,
    this.quietPeriods,
  });

  factory _$DashboardAnalyticsAggregateImpl.fromJson(
    Map<String, dynamic> json,
  ) => _$$DashboardAnalyticsAggregateImplFromJson(json);

  @override
  @JsonKey()
  final int shopCount;
  @override
  @JsonKey()
  final int reservationCount;
  @override
  @JsonKey()
  final int pendingReservationRequestCount;
  @override
  @JsonKey()
  final int eventCount;
  @override
  @JsonKey()
  final int reviewCount;
  @override
  final double? averageRating;
  @override
  @JsonKey()
  final int communityPostCount;
  @override
  @JsonKey()
  final int memberCount;
  @override
  @JsonKey()
  final int employeeCount;
  @override
  @JsonKey()
  final int tableCount;
  @override
  @JsonKey()
  final int menuCount;
  @override
  final QuietPeriodSummary? quietPeriods;

  @override
  String toString() {
    return 'DashboardAnalyticsAggregate(shopCount: $shopCount, reservationCount: $reservationCount, pendingReservationRequestCount: $pendingReservationRequestCount, eventCount: $eventCount, reviewCount: $reviewCount, averageRating: $averageRating, communityPostCount: $communityPostCount, memberCount: $memberCount, employeeCount: $employeeCount, tableCount: $tableCount, menuCount: $menuCount, quietPeriods: $quietPeriods)';
  }

  @override
  bool operator ==(Object other) {
    return identical(this, other) ||
        (other.runtimeType == runtimeType &&
            other is _$DashboardAnalyticsAggregateImpl &&
            (identical(other.shopCount, shopCount) ||
                other.shopCount == shopCount) &&
            (identical(other.reservationCount, reservationCount) ||
                other.reservationCount == reservationCount) &&
            (identical(
                  other.pendingReservationRequestCount,
                  pendingReservationRequestCount,
                ) ||
                other.pendingReservationRequestCount ==
                    pendingReservationRequestCount) &&
            (identical(other.eventCount, eventCount) ||
                other.eventCount == eventCount) &&
            (identical(other.reviewCount, reviewCount) ||
                other.reviewCount == reviewCount) &&
            (identical(other.averageRating, averageRating) ||
                other.averageRating == averageRating) &&
            (identical(other.communityPostCount, communityPostCount) ||
                other.communityPostCount == communityPostCount) &&
            (identical(other.memberCount, memberCount) ||
                other.memberCount == memberCount) &&
            (identical(other.employeeCount, employeeCount) ||
                other.employeeCount == employeeCount) &&
            (identical(other.tableCount, tableCount) ||
                other.tableCount == tableCount) &&
            (identical(other.menuCount, menuCount) ||
                other.menuCount == menuCount) &&
            (identical(other.quietPeriods, quietPeriods) ||
                other.quietPeriods == quietPeriods));
  }

  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  int get hashCode => Object.hash(
    runtimeType,
    shopCount,
    reservationCount,
    pendingReservationRequestCount,
    eventCount,
    reviewCount,
    averageRating,
    communityPostCount,
    memberCount,
    employeeCount,
    tableCount,
    menuCount,
    quietPeriods,
  );

  /// Create a copy of DashboardAnalyticsAggregate
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  @pragma('vm:prefer-inline')
  _$$DashboardAnalyticsAggregateImplCopyWith<_$DashboardAnalyticsAggregateImpl>
  get copyWith =>
      __$$DashboardAnalyticsAggregateImplCopyWithImpl<
        _$DashboardAnalyticsAggregateImpl
      >(this, _$identity);

  @override
  Map<String, dynamic> toJson() {
    return _$$DashboardAnalyticsAggregateImplToJson(this);
  }
}

abstract class _DashboardAnalyticsAggregate
    implements DashboardAnalyticsAggregate {
  const factory _DashboardAnalyticsAggregate({
    final int shopCount,
    final int reservationCount,
    final int pendingReservationRequestCount,
    final int eventCount,
    final int reviewCount,
    final double? averageRating,
    final int communityPostCount,
    final int memberCount,
    final int employeeCount,
    final int tableCount,
    final int menuCount,
    final QuietPeriodSummary? quietPeriods,
  }) = _$DashboardAnalyticsAggregateImpl;

  factory _DashboardAnalyticsAggregate.fromJson(Map<String, dynamic> json) =
      _$DashboardAnalyticsAggregateImpl.fromJson;

  @override
  int get shopCount;
  @override
  int get reservationCount;
  @override
  int get pendingReservationRequestCount;
  @override
  int get eventCount;
  @override
  int get reviewCount;
  @override
  double? get averageRating;
  @override
  int get communityPostCount;
  @override
  int get memberCount;
  @override
  int get employeeCount;
  @override
  int get tableCount;
  @override
  int get menuCount;
  @override
  QuietPeriodSummary? get quietPeriods;

  /// Create a copy of DashboardAnalyticsAggregate
  /// with the given fields replaced by the non-null parameter values.
  @override
  @JsonKey(includeFromJson: false, includeToJson: false)
  _$$DashboardAnalyticsAggregateImplCopyWith<_$DashboardAnalyticsAggregateImpl>
  get copyWith => throw _privateConstructorUsedError;
}

DashboardShopAnalytics _$DashboardShopAnalyticsFromJson(
  Map<String, dynamic> json,
) {
  return _DashboardShopAnalytics.fromJson(json);
}

/// @nodoc
mixin _$DashboardShopAnalytics {
  String get shopId => throw _privateConstructorUsedError;
  String get shopName => throw _privateConstructorUsedError;
  String? get city => throw _privateConstructorUsedError;
  int get reservationCount => throw _privateConstructorUsedError;
  int get pendingReservationRequestCount => throw _privateConstructorUsedError;
  int get eventCount => throw _privateConstructorUsedError;
  int get reviewCount => throw _privateConstructorUsedError;
  double? get averageRating => throw _privateConstructorUsedError;
  int get communityPostCount => throw _privateConstructorUsedError;
  int get memberCount => throw _privateConstructorUsedError;
  int get employeeCount => throw _privateConstructorUsedError;
  int get tableCount => throw _privateConstructorUsedError;
  int get menuCount => throw _privateConstructorUsedError;
  QuietPeriodSummary? get quietPeriods => throw _privateConstructorUsedError;

  /// Serializes this DashboardShopAnalytics to a JSON map.
  Map<String, dynamic> toJson() => throw _privateConstructorUsedError;

  /// Create a copy of DashboardShopAnalytics
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  $DashboardShopAnalyticsCopyWith<DashboardShopAnalytics> get copyWith =>
      throw _privateConstructorUsedError;
}

/// @nodoc
abstract class $DashboardShopAnalyticsCopyWith<$Res> {
  factory $DashboardShopAnalyticsCopyWith(
    DashboardShopAnalytics value,
    $Res Function(DashboardShopAnalytics) then,
  ) = _$DashboardShopAnalyticsCopyWithImpl<$Res, DashboardShopAnalytics>;
  @useResult
  $Res call({
    String shopId,
    String shopName,
    String? city,
    int reservationCount,
    int pendingReservationRequestCount,
    int eventCount,
    int reviewCount,
    double? averageRating,
    int communityPostCount,
    int memberCount,
    int employeeCount,
    int tableCount,
    int menuCount,
    QuietPeriodSummary? quietPeriods,
  });

  $QuietPeriodSummaryCopyWith<$Res>? get quietPeriods;
}

/// @nodoc
class _$DashboardShopAnalyticsCopyWithImpl<
  $Res,
  $Val extends DashboardShopAnalytics
>
    implements $DashboardShopAnalyticsCopyWith<$Res> {
  _$DashboardShopAnalyticsCopyWithImpl(this._value, this._then);

  // ignore: unused_field
  final $Val _value;
  // ignore: unused_field
  final $Res Function($Val) _then;

  /// Create a copy of DashboardShopAnalytics
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? shopId = null,
    Object? shopName = null,
    Object? city = freezed,
    Object? reservationCount = null,
    Object? pendingReservationRequestCount = null,
    Object? eventCount = null,
    Object? reviewCount = null,
    Object? averageRating = freezed,
    Object? communityPostCount = null,
    Object? memberCount = null,
    Object? employeeCount = null,
    Object? tableCount = null,
    Object? menuCount = null,
    Object? quietPeriods = freezed,
  }) {
    return _then(
      _value.copyWith(
            shopId: null == shopId
                ? _value.shopId
                : shopId // ignore: cast_nullable_to_non_nullable
                      as String,
            shopName: null == shopName
                ? _value.shopName
                : shopName // ignore: cast_nullable_to_non_nullable
                      as String,
            city: freezed == city
                ? _value.city
                : city // ignore: cast_nullable_to_non_nullable
                      as String?,
            reservationCount: null == reservationCount
                ? _value.reservationCount
                : reservationCount // ignore: cast_nullable_to_non_nullable
                      as int,
            pendingReservationRequestCount:
                null == pendingReservationRequestCount
                ? _value.pendingReservationRequestCount
                : pendingReservationRequestCount // ignore: cast_nullable_to_non_nullable
                      as int,
            eventCount: null == eventCount
                ? _value.eventCount
                : eventCount // ignore: cast_nullable_to_non_nullable
                      as int,
            reviewCount: null == reviewCount
                ? _value.reviewCount
                : reviewCount // ignore: cast_nullable_to_non_nullable
                      as int,
            averageRating: freezed == averageRating
                ? _value.averageRating
                : averageRating // ignore: cast_nullable_to_non_nullable
                      as double?,
            communityPostCount: null == communityPostCount
                ? _value.communityPostCount
                : communityPostCount // ignore: cast_nullable_to_non_nullable
                      as int,
            memberCount: null == memberCount
                ? _value.memberCount
                : memberCount // ignore: cast_nullable_to_non_nullable
                      as int,
            employeeCount: null == employeeCount
                ? _value.employeeCount
                : employeeCount // ignore: cast_nullable_to_non_nullable
                      as int,
            tableCount: null == tableCount
                ? _value.tableCount
                : tableCount // ignore: cast_nullable_to_non_nullable
                      as int,
            menuCount: null == menuCount
                ? _value.menuCount
                : menuCount // ignore: cast_nullable_to_non_nullable
                      as int,
            quietPeriods: freezed == quietPeriods
                ? _value.quietPeriods
                : quietPeriods // ignore: cast_nullable_to_non_nullable
                      as QuietPeriodSummary?,
          )
          as $Val,
    );
  }

  /// Create a copy of DashboardShopAnalytics
  /// with the given fields replaced by the non-null parameter values.
  @override
  @pragma('vm:prefer-inline')
  $QuietPeriodSummaryCopyWith<$Res>? get quietPeriods {
    if (_value.quietPeriods == null) {
      return null;
    }

    return $QuietPeriodSummaryCopyWith<$Res>(_value.quietPeriods!, (value) {
      return _then(_value.copyWith(quietPeriods: value) as $Val);
    });
  }
}

/// @nodoc
abstract class _$$DashboardShopAnalyticsImplCopyWith<$Res>
    implements $DashboardShopAnalyticsCopyWith<$Res> {
  factory _$$DashboardShopAnalyticsImplCopyWith(
    _$DashboardShopAnalyticsImpl value,
    $Res Function(_$DashboardShopAnalyticsImpl) then,
  ) = __$$DashboardShopAnalyticsImplCopyWithImpl<$Res>;
  @override
  @useResult
  $Res call({
    String shopId,
    String shopName,
    String? city,
    int reservationCount,
    int pendingReservationRequestCount,
    int eventCount,
    int reviewCount,
    double? averageRating,
    int communityPostCount,
    int memberCount,
    int employeeCount,
    int tableCount,
    int menuCount,
    QuietPeriodSummary? quietPeriods,
  });

  @override
  $QuietPeriodSummaryCopyWith<$Res>? get quietPeriods;
}

/// @nodoc
class __$$DashboardShopAnalyticsImplCopyWithImpl<$Res>
    extends
        _$DashboardShopAnalyticsCopyWithImpl<$Res, _$DashboardShopAnalyticsImpl>
    implements _$$DashboardShopAnalyticsImplCopyWith<$Res> {
  __$$DashboardShopAnalyticsImplCopyWithImpl(
    _$DashboardShopAnalyticsImpl _value,
    $Res Function(_$DashboardShopAnalyticsImpl) _then,
  ) : super(_value, _then);

  /// Create a copy of DashboardShopAnalytics
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? shopId = null,
    Object? shopName = null,
    Object? city = freezed,
    Object? reservationCount = null,
    Object? pendingReservationRequestCount = null,
    Object? eventCount = null,
    Object? reviewCount = null,
    Object? averageRating = freezed,
    Object? communityPostCount = null,
    Object? memberCount = null,
    Object? employeeCount = null,
    Object? tableCount = null,
    Object? menuCount = null,
    Object? quietPeriods = freezed,
  }) {
    return _then(
      _$DashboardShopAnalyticsImpl(
        shopId: null == shopId
            ? _value.shopId
            : shopId // ignore: cast_nullable_to_non_nullable
                  as String,
        shopName: null == shopName
            ? _value.shopName
            : shopName // ignore: cast_nullable_to_non_nullable
                  as String,
        city: freezed == city
            ? _value.city
            : city // ignore: cast_nullable_to_non_nullable
                  as String?,
        reservationCount: null == reservationCount
            ? _value.reservationCount
            : reservationCount // ignore: cast_nullable_to_non_nullable
                  as int,
        pendingReservationRequestCount: null == pendingReservationRequestCount
            ? _value.pendingReservationRequestCount
            : pendingReservationRequestCount // ignore: cast_nullable_to_non_nullable
                  as int,
        eventCount: null == eventCount
            ? _value.eventCount
            : eventCount // ignore: cast_nullable_to_non_nullable
                  as int,
        reviewCount: null == reviewCount
            ? _value.reviewCount
            : reviewCount // ignore: cast_nullable_to_non_nullable
                  as int,
        averageRating: freezed == averageRating
            ? _value.averageRating
            : averageRating // ignore: cast_nullable_to_non_nullable
                  as double?,
        communityPostCount: null == communityPostCount
            ? _value.communityPostCount
            : communityPostCount // ignore: cast_nullable_to_non_nullable
                  as int,
        memberCount: null == memberCount
            ? _value.memberCount
            : memberCount // ignore: cast_nullable_to_non_nullable
                  as int,
        employeeCount: null == employeeCount
            ? _value.employeeCount
            : employeeCount // ignore: cast_nullable_to_non_nullable
                  as int,
        tableCount: null == tableCount
            ? _value.tableCount
            : tableCount // ignore: cast_nullable_to_non_nullable
                  as int,
        menuCount: null == menuCount
            ? _value.menuCount
            : menuCount // ignore: cast_nullable_to_non_nullable
                  as int,
        quietPeriods: freezed == quietPeriods
            ? _value.quietPeriods
            : quietPeriods // ignore: cast_nullable_to_non_nullable
                  as QuietPeriodSummary?,
      ),
    );
  }
}

/// @nodoc
@JsonSerializable()
class _$DashboardShopAnalyticsImpl implements _DashboardShopAnalytics {
  const _$DashboardShopAnalyticsImpl({
    required this.shopId,
    required this.shopName,
    this.city,
    this.reservationCount = 0,
    this.pendingReservationRequestCount = 0,
    this.eventCount = 0,
    this.reviewCount = 0,
    this.averageRating,
    this.communityPostCount = 0,
    this.memberCount = 0,
    this.employeeCount = 0,
    this.tableCount = 0,
    this.menuCount = 0,
    this.quietPeriods,
  });

  factory _$DashboardShopAnalyticsImpl.fromJson(Map<String, dynamic> json) =>
      _$$DashboardShopAnalyticsImplFromJson(json);

  @override
  final String shopId;
  @override
  final String shopName;
  @override
  final String? city;
  @override
  @JsonKey()
  final int reservationCount;
  @override
  @JsonKey()
  final int pendingReservationRequestCount;
  @override
  @JsonKey()
  final int eventCount;
  @override
  @JsonKey()
  final int reviewCount;
  @override
  final double? averageRating;
  @override
  @JsonKey()
  final int communityPostCount;
  @override
  @JsonKey()
  final int memberCount;
  @override
  @JsonKey()
  final int employeeCount;
  @override
  @JsonKey()
  final int tableCount;
  @override
  @JsonKey()
  final int menuCount;
  @override
  final QuietPeriodSummary? quietPeriods;

  @override
  String toString() {
    return 'DashboardShopAnalytics(shopId: $shopId, shopName: $shopName, city: $city, reservationCount: $reservationCount, pendingReservationRequestCount: $pendingReservationRequestCount, eventCount: $eventCount, reviewCount: $reviewCount, averageRating: $averageRating, communityPostCount: $communityPostCount, memberCount: $memberCount, employeeCount: $employeeCount, tableCount: $tableCount, menuCount: $menuCount, quietPeriods: $quietPeriods)';
  }

  @override
  bool operator ==(Object other) {
    return identical(this, other) ||
        (other.runtimeType == runtimeType &&
            other is _$DashboardShopAnalyticsImpl &&
            (identical(other.shopId, shopId) || other.shopId == shopId) &&
            (identical(other.shopName, shopName) ||
                other.shopName == shopName) &&
            (identical(other.city, city) || other.city == city) &&
            (identical(other.reservationCount, reservationCount) ||
                other.reservationCount == reservationCount) &&
            (identical(
                  other.pendingReservationRequestCount,
                  pendingReservationRequestCount,
                ) ||
                other.pendingReservationRequestCount ==
                    pendingReservationRequestCount) &&
            (identical(other.eventCount, eventCount) ||
                other.eventCount == eventCount) &&
            (identical(other.reviewCount, reviewCount) ||
                other.reviewCount == reviewCount) &&
            (identical(other.averageRating, averageRating) ||
                other.averageRating == averageRating) &&
            (identical(other.communityPostCount, communityPostCount) ||
                other.communityPostCount == communityPostCount) &&
            (identical(other.memberCount, memberCount) ||
                other.memberCount == memberCount) &&
            (identical(other.employeeCount, employeeCount) ||
                other.employeeCount == employeeCount) &&
            (identical(other.tableCount, tableCount) ||
                other.tableCount == tableCount) &&
            (identical(other.menuCount, menuCount) ||
                other.menuCount == menuCount) &&
            (identical(other.quietPeriods, quietPeriods) ||
                other.quietPeriods == quietPeriods));
  }

  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  int get hashCode => Object.hash(
    runtimeType,
    shopId,
    shopName,
    city,
    reservationCount,
    pendingReservationRequestCount,
    eventCount,
    reviewCount,
    averageRating,
    communityPostCount,
    memberCount,
    employeeCount,
    tableCount,
    menuCount,
    quietPeriods,
  );

  /// Create a copy of DashboardShopAnalytics
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  @pragma('vm:prefer-inline')
  _$$DashboardShopAnalyticsImplCopyWith<_$DashboardShopAnalyticsImpl>
  get copyWith =>
      __$$DashboardShopAnalyticsImplCopyWithImpl<_$DashboardShopAnalyticsImpl>(
        this,
        _$identity,
      );

  @override
  Map<String, dynamic> toJson() {
    return _$$DashboardShopAnalyticsImplToJson(this);
  }
}

abstract class _DashboardShopAnalytics implements DashboardShopAnalytics {
  const factory _DashboardShopAnalytics({
    required final String shopId,
    required final String shopName,
    final String? city,
    final int reservationCount,
    final int pendingReservationRequestCount,
    final int eventCount,
    final int reviewCount,
    final double? averageRating,
    final int communityPostCount,
    final int memberCount,
    final int employeeCount,
    final int tableCount,
    final int menuCount,
    final QuietPeriodSummary? quietPeriods,
  }) = _$DashboardShopAnalyticsImpl;

  factory _DashboardShopAnalytics.fromJson(Map<String, dynamic> json) =
      _$DashboardShopAnalyticsImpl.fromJson;

  @override
  String get shopId;
  @override
  String get shopName;
  @override
  String? get city;
  @override
  int get reservationCount;
  @override
  int get pendingReservationRequestCount;
  @override
  int get eventCount;
  @override
  int get reviewCount;
  @override
  double? get averageRating;
  @override
  int get communityPostCount;
  @override
  int get memberCount;
  @override
  int get employeeCount;
  @override
  int get tableCount;
  @override
  int get menuCount;
  @override
  QuietPeriodSummary? get quietPeriods;

  /// Create a copy of DashboardShopAnalytics
  /// with the given fields replaced by the non-null parameter values.
  @override
  @JsonKey(includeFromJson: false, includeToJson: false)
  _$$DashboardShopAnalyticsImplCopyWith<_$DashboardShopAnalyticsImpl>
  get copyWith => throw _privateConstructorUsedError;
}

QuietSlot _$QuietSlotFromJson(Map<String, dynamic> json) {
  return _QuietSlot.fromJson(json);
}

/// @nodoc
mixin _$QuietSlot {
  String get weekday => throw _privateConstructorUsedError;
  String get daypart => throw _privateConstructorUsedError;
  int get count => throw _privateConstructorUsedError;

  /// Serializes this QuietSlot to a JSON map.
  Map<String, dynamic> toJson() => throw _privateConstructorUsedError;

  /// Create a copy of QuietSlot
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  $QuietSlotCopyWith<QuietSlot> get copyWith =>
      throw _privateConstructorUsedError;
}

/// @nodoc
abstract class $QuietSlotCopyWith<$Res> {
  factory $QuietSlotCopyWith(QuietSlot value, $Res Function(QuietSlot) then) =
      _$QuietSlotCopyWithImpl<$Res, QuietSlot>;
  @useResult
  $Res call({String weekday, String daypart, int count});
}

/// @nodoc
class _$QuietSlotCopyWithImpl<$Res, $Val extends QuietSlot>
    implements $QuietSlotCopyWith<$Res> {
  _$QuietSlotCopyWithImpl(this._value, this._then);

  // ignore: unused_field
  final $Val _value;
  // ignore: unused_field
  final $Res Function($Val) _then;

  /// Create a copy of QuietSlot
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? weekday = null,
    Object? daypart = null,
    Object? count = null,
  }) {
    return _then(
      _value.copyWith(
            weekday: null == weekday
                ? _value.weekday
                : weekday // ignore: cast_nullable_to_non_nullable
                      as String,
            daypart: null == daypart
                ? _value.daypart
                : daypart // ignore: cast_nullable_to_non_nullable
                      as String,
            count: null == count
                ? _value.count
                : count // ignore: cast_nullable_to_non_nullable
                      as int,
          )
          as $Val,
    );
  }
}

/// @nodoc
abstract class _$$QuietSlotImplCopyWith<$Res>
    implements $QuietSlotCopyWith<$Res> {
  factory _$$QuietSlotImplCopyWith(
    _$QuietSlotImpl value,
    $Res Function(_$QuietSlotImpl) then,
  ) = __$$QuietSlotImplCopyWithImpl<$Res>;
  @override
  @useResult
  $Res call({String weekday, String daypart, int count});
}

/// @nodoc
class __$$QuietSlotImplCopyWithImpl<$Res>
    extends _$QuietSlotCopyWithImpl<$Res, _$QuietSlotImpl>
    implements _$$QuietSlotImplCopyWith<$Res> {
  __$$QuietSlotImplCopyWithImpl(
    _$QuietSlotImpl _value,
    $Res Function(_$QuietSlotImpl) _then,
  ) : super(_value, _then);

  /// Create a copy of QuietSlot
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? weekday = null,
    Object? daypart = null,
    Object? count = null,
  }) {
    return _then(
      _$QuietSlotImpl(
        weekday: null == weekday
            ? _value.weekday
            : weekday // ignore: cast_nullable_to_non_nullable
                  as String,
        daypart: null == daypart
            ? _value.daypart
            : daypart // ignore: cast_nullable_to_non_nullable
                  as String,
        count: null == count
            ? _value.count
            : count // ignore: cast_nullable_to_non_nullable
                  as int,
      ),
    );
  }
}

/// @nodoc
@JsonSerializable()
class _$QuietSlotImpl implements _QuietSlot {
  const _$QuietSlotImpl({
    required this.weekday,
    required this.daypart,
    this.count = 0,
  });

  factory _$QuietSlotImpl.fromJson(Map<String, dynamic> json) =>
      _$$QuietSlotImplFromJson(json);

  @override
  final String weekday;
  @override
  final String daypart;
  @override
  @JsonKey()
  final int count;

  @override
  String toString() {
    return 'QuietSlot(weekday: $weekday, daypart: $daypart, count: $count)';
  }

  @override
  bool operator ==(Object other) {
    return identical(this, other) ||
        (other.runtimeType == runtimeType &&
            other is _$QuietSlotImpl &&
            (identical(other.weekday, weekday) || other.weekday == weekday) &&
            (identical(other.daypart, daypart) || other.daypart == daypart) &&
            (identical(other.count, count) || other.count == count));
  }

  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  int get hashCode => Object.hash(runtimeType, weekday, daypart, count);

  /// Create a copy of QuietSlot
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  @pragma('vm:prefer-inline')
  _$$QuietSlotImplCopyWith<_$QuietSlotImpl> get copyWith =>
      __$$QuietSlotImplCopyWithImpl<_$QuietSlotImpl>(this, _$identity);

  @override
  Map<String, dynamic> toJson() {
    return _$$QuietSlotImplToJson(this);
  }
}

abstract class _QuietSlot implements QuietSlot {
  const factory _QuietSlot({
    required final String weekday,
    required final String daypart,
    final int count,
  }) = _$QuietSlotImpl;

  factory _QuietSlot.fromJson(Map<String, dynamic> json) =
      _$QuietSlotImpl.fromJson;

  @override
  String get weekday;
  @override
  String get daypart;
  @override
  int get count;

  /// Create a copy of QuietSlot
  /// with the given fields replaced by the non-null parameter values.
  @override
  @JsonKey(includeFromJson: false, includeToJson: false)
  _$$QuietSlotImplCopyWith<_$QuietSlotImpl> get copyWith =>
      throw _privateConstructorUsedError;
}

QuietPeriodSummary _$QuietPeriodSummaryFromJson(Map<String, dynamic> json) {
  return _QuietPeriodSummary.fromJson(json);
}

/// @nodoc
mixin _$QuietPeriodSummary {
  int get windowDays => throw _privateConstructorUsedError;
  int get totalEvents => throw _privateConstructorUsedError;
  bool get insufficientData => throw _privateConstructorUsedError;
  List<QuietSlot> get slots => throw _privateConstructorUsedError;
  List<QuietSlot> get quietest => throw _privateConstructorUsedError;

  /// Serializes this QuietPeriodSummary to a JSON map.
  Map<String, dynamic> toJson() => throw _privateConstructorUsedError;

  /// Create a copy of QuietPeriodSummary
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  $QuietPeriodSummaryCopyWith<QuietPeriodSummary> get copyWith =>
      throw _privateConstructorUsedError;
}

/// @nodoc
abstract class $QuietPeriodSummaryCopyWith<$Res> {
  factory $QuietPeriodSummaryCopyWith(
    QuietPeriodSummary value,
    $Res Function(QuietPeriodSummary) then,
  ) = _$QuietPeriodSummaryCopyWithImpl<$Res, QuietPeriodSummary>;
  @useResult
  $Res call({
    int windowDays,
    int totalEvents,
    bool insufficientData,
    List<QuietSlot> slots,
    List<QuietSlot> quietest,
  });
}

/// @nodoc
class _$QuietPeriodSummaryCopyWithImpl<$Res, $Val extends QuietPeriodSummary>
    implements $QuietPeriodSummaryCopyWith<$Res> {
  _$QuietPeriodSummaryCopyWithImpl(this._value, this._then);

  // ignore: unused_field
  final $Val _value;
  // ignore: unused_field
  final $Res Function($Val) _then;

  /// Create a copy of QuietPeriodSummary
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? windowDays = null,
    Object? totalEvents = null,
    Object? insufficientData = null,
    Object? slots = null,
    Object? quietest = null,
  }) {
    return _then(
      _value.copyWith(
            windowDays: null == windowDays
                ? _value.windowDays
                : windowDays // ignore: cast_nullable_to_non_nullable
                      as int,
            totalEvents: null == totalEvents
                ? _value.totalEvents
                : totalEvents // ignore: cast_nullable_to_non_nullable
                      as int,
            insufficientData: null == insufficientData
                ? _value.insufficientData
                : insufficientData // ignore: cast_nullable_to_non_nullable
                      as bool,
            slots: null == slots
                ? _value.slots
                : slots // ignore: cast_nullable_to_non_nullable
                      as List<QuietSlot>,
            quietest: null == quietest
                ? _value.quietest
                : quietest // ignore: cast_nullable_to_non_nullable
                      as List<QuietSlot>,
          )
          as $Val,
    );
  }
}

/// @nodoc
abstract class _$$QuietPeriodSummaryImplCopyWith<$Res>
    implements $QuietPeriodSummaryCopyWith<$Res> {
  factory _$$QuietPeriodSummaryImplCopyWith(
    _$QuietPeriodSummaryImpl value,
    $Res Function(_$QuietPeriodSummaryImpl) then,
  ) = __$$QuietPeriodSummaryImplCopyWithImpl<$Res>;
  @override
  @useResult
  $Res call({
    int windowDays,
    int totalEvents,
    bool insufficientData,
    List<QuietSlot> slots,
    List<QuietSlot> quietest,
  });
}

/// @nodoc
class __$$QuietPeriodSummaryImplCopyWithImpl<$Res>
    extends _$QuietPeriodSummaryCopyWithImpl<$Res, _$QuietPeriodSummaryImpl>
    implements _$$QuietPeriodSummaryImplCopyWith<$Res> {
  __$$QuietPeriodSummaryImplCopyWithImpl(
    _$QuietPeriodSummaryImpl _value,
    $Res Function(_$QuietPeriodSummaryImpl) _then,
  ) : super(_value, _then);

  /// Create a copy of QuietPeriodSummary
  /// with the given fields replaced by the non-null parameter values.
  @pragma('vm:prefer-inline')
  @override
  $Res call({
    Object? windowDays = null,
    Object? totalEvents = null,
    Object? insufficientData = null,
    Object? slots = null,
    Object? quietest = null,
  }) {
    return _then(
      _$QuietPeriodSummaryImpl(
        windowDays: null == windowDays
            ? _value.windowDays
            : windowDays // ignore: cast_nullable_to_non_nullable
                  as int,
        totalEvents: null == totalEvents
            ? _value.totalEvents
            : totalEvents // ignore: cast_nullable_to_non_nullable
                  as int,
        insufficientData: null == insufficientData
            ? _value.insufficientData
            : insufficientData // ignore: cast_nullable_to_non_nullable
                  as bool,
        slots: null == slots
            ? _value._slots
            : slots // ignore: cast_nullable_to_non_nullable
                  as List<QuietSlot>,
        quietest: null == quietest
            ? _value._quietest
            : quietest // ignore: cast_nullable_to_non_nullable
                  as List<QuietSlot>,
      ),
    );
  }
}

/// @nodoc
@JsonSerializable()
class _$QuietPeriodSummaryImpl implements _QuietPeriodSummary {
  const _$QuietPeriodSummaryImpl({
    this.windowDays = 28,
    this.totalEvents = 0,
    this.insufficientData = true,
    final List<QuietSlot> slots = const [],
    final List<QuietSlot> quietest = const [],
  }) : _slots = slots,
       _quietest = quietest;

  factory _$QuietPeriodSummaryImpl.fromJson(Map<String, dynamic> json) =>
      _$$QuietPeriodSummaryImplFromJson(json);

  @override
  @JsonKey()
  final int windowDays;
  @override
  @JsonKey()
  final int totalEvents;
  @override
  @JsonKey()
  final bool insufficientData;
  final List<QuietSlot> _slots;
  @override
  @JsonKey()
  List<QuietSlot> get slots {
    if (_slots is EqualUnmodifiableListView) return _slots;
    // ignore: implicit_dynamic_type
    return EqualUnmodifiableListView(_slots);
  }

  final List<QuietSlot> _quietest;
  @override
  @JsonKey()
  List<QuietSlot> get quietest {
    if (_quietest is EqualUnmodifiableListView) return _quietest;
    // ignore: implicit_dynamic_type
    return EqualUnmodifiableListView(_quietest);
  }

  @override
  String toString() {
    return 'QuietPeriodSummary(windowDays: $windowDays, totalEvents: $totalEvents, insufficientData: $insufficientData, slots: $slots, quietest: $quietest)';
  }

  @override
  bool operator ==(Object other) {
    return identical(this, other) ||
        (other.runtimeType == runtimeType &&
            other is _$QuietPeriodSummaryImpl &&
            (identical(other.windowDays, windowDays) ||
                other.windowDays == windowDays) &&
            (identical(other.totalEvents, totalEvents) ||
                other.totalEvents == totalEvents) &&
            (identical(other.insufficientData, insufficientData) ||
                other.insufficientData == insufficientData) &&
            const DeepCollectionEquality().equals(other._slots, _slots) &&
            const DeepCollectionEquality().equals(other._quietest, _quietest));
  }

  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  int get hashCode => Object.hash(
    runtimeType,
    windowDays,
    totalEvents,
    insufficientData,
    const DeepCollectionEquality().hash(_slots),
    const DeepCollectionEquality().hash(_quietest),
  );

  /// Create a copy of QuietPeriodSummary
  /// with the given fields replaced by the non-null parameter values.
  @JsonKey(includeFromJson: false, includeToJson: false)
  @override
  @pragma('vm:prefer-inline')
  _$$QuietPeriodSummaryImplCopyWith<_$QuietPeriodSummaryImpl> get copyWith =>
      __$$QuietPeriodSummaryImplCopyWithImpl<_$QuietPeriodSummaryImpl>(
        this,
        _$identity,
      );

  @override
  Map<String, dynamic> toJson() {
    return _$$QuietPeriodSummaryImplToJson(this);
  }
}

abstract class _QuietPeriodSummary implements QuietPeriodSummary {
  const factory _QuietPeriodSummary({
    final int windowDays,
    final int totalEvents,
    final bool insufficientData,
    final List<QuietSlot> slots,
    final List<QuietSlot> quietest,
  }) = _$QuietPeriodSummaryImpl;

  factory _QuietPeriodSummary.fromJson(Map<String, dynamic> json) =
      _$QuietPeriodSummaryImpl.fromJson;

  @override
  int get windowDays;
  @override
  int get totalEvents;
  @override
  bool get insufficientData;
  @override
  List<QuietSlot> get slots;
  @override
  List<QuietSlot> get quietest;

  /// Create a copy of QuietPeriodSummary
  /// with the given fields replaced by the non-null parameter values.
  @override
  @JsonKey(includeFromJson: false, includeToJson: false)
  _$$QuietPeriodSummaryImplCopyWith<_$QuietPeriodSummaryImpl> get copyWith =>
      throw _privateConstructorUsedError;
}
