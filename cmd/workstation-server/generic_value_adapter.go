package main

import servershared "workstation-cfn/internal/server/shared"

var (
	nullInt              = servershared.NullInt
	nullFloat            = servershared.NullFloat
	mapScan              = servershared.MapScan
	percentAny           = servershared.PercentAny
	avgFloatFromMaps     = servershared.AvgFloatFromMaps
	round1               = servershared.Round1
	int64PtrValue        = servershared.Int64PtrValue
	float64PtrValue      = servershared.Float64PtrValue
	firstFloat           = servershared.FirstFloat
	toFloat              = servershared.ToFloat
	intValue             = servershared.IntValue
	numberValue          = servershared.NumberValue
	optionalInt64Value   = servershared.OptionalInt64Value
	optionalFloat64Value = servershared.OptionalFloat64Value
	boolValue            = servershared.BoolValue
	stringSliceValue     = servershared.StringSliceValue
	stringValue          = servershared.StringValue
	stringDefault        = servershared.StringDefault
	firstNonNil          = servershared.FirstNonNil
	firstNonEmpty        = servershared.FirstNonEmpty
)
