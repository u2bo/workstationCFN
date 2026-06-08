package main

import servershared "workstation-cfn/internal/server/shared"

var (
	nullInt              = servershared.NullInt
	avgFloatFromMaps     = servershared.AvgFloatFromMaps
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
