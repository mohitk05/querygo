package main

import (
	arrow "github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
)

type ArrowTypes struct {
	Int8Type            arrow.Int8Type
	Int16Type           arrow.Int16Type
	Int32Type           arrow.Int32Type
	Int64Type           arrow.Int64Type
	UInt8Type           arrow.Uint8Type
	UInt16Type          arrow.Uint16Type
	UInt32Type          arrow.Uint32Type
	UInt64Type          arrow.Uint64Type
	FloatType           arrow.Float32Type
	DoubleType          arrow.Float64Type
	StringType          arrow.StringType
	BinaryType          arrow.BinaryType
	DateDayType         arrow.Date32Type
	IntervalDayTimeType arrow.DayTimeIntervalType
}

func NewArrowTypes() *ArrowTypes {
	return &ArrowTypes{
		Int8Type:            arrow.Int8Type{},
		Int16Type:           arrow.Int16Type{},
		Int32Type:           arrow.Int32Type{},
		Int64Type:           arrow.Int64Type{},
		UInt8Type:           arrow.Uint8Type{},
		UInt16Type:          arrow.Uint16Type{},
		UInt32Type:          arrow.Uint32Type{},
		UInt64Type:          arrow.Uint64Type{},
		FloatType:           arrow.Float32Type{},
		DoubleType:          arrow.Float64Type{},
		StringType:          arrow.StringType{},
		BinaryType:          arrow.BinaryType{},
		DateDayType:         arrow.Date32Type{},
		IntervalDayTimeType: arrow.DayTimeIntervalType{},
	}
}

type ColumnVector interface {
	GetType() arrow.DataType
	GetValue(i int) interface{}
	Size() int
	Close()
}

type ArrowFieldVector struct {
	field arrow.Array
}

func (v *ArrowFieldVector) GetType() arrow.DataType {
	return v.field.DataType()
}

func (v *ArrowFieldVector) GetValue(i int) interface{} {
	if v.field.IsNull(i) {
		return nil
	}

	switch v.field.DataType().ID() {
	case arrow.INT8:
		return v.field.(*array.Int8).Value(i)
	case arrow.INT16:
		return v.field.(*array.Int16).Value(i)
	case arrow.INT32:
		return v.field.(*array.Int32).Value(i)
	case arrow.INT64:
		return v.field.(*array.Int64).Value(i)
	case arrow.UINT8:
		return v.field.(*array.Uint8).Value(i)
	case arrow.UINT16:
		return v.field.(*array.Uint16).Value(i)
	case arrow.UINT32:
		return v.field.(*array.Uint32).Value(i)
	case arrow.UINT64:
		return v.field.(*array.Uint64).Value(i)
	case arrow.FLOAT32:
		return v.field.(*array.Float32).Value(i)
	case arrow.FLOAT64:
		return v.field.(*array.Float64).Value(i)
	case arrow.STRING:
		return v.field.(*array.String).Value(i)
	case arrow.BINARY:
		return v.field.(*array.Binary).Value(i)
	case arrow.DATE32:
		return v.field.(*array.Date32).Value(i)
	case arrow.INTERVAL_DAY_TIME:
		return v.field.(*array.DayTimeInterval).Value(i)
	default:
		panic("Unsupported vector type: " + v.field.DataType().String())
	}
}

func (v *ArrowFieldVector) Size() int {
	return int(v.field.Len())
}

func (v *ArrowFieldVector) Close() {
	v.field.Release()
}

// LiteralValueVector

type LiteralValueVector struct {
	arrowType arrow.DataType
	value     interface{}
	size      int
}

func (v *LiteralValueVector) GetType() arrow.DataType {
	return v.arrowType
}

func (v *LiteralValueVector) GetValue(i int) interface{} {
	if i >= v.size {
		panic("Index out of bounds")
	}
	return v.value
}

func (v *LiteralValueVector) Size() int {
	return v.size
}

func (v *LiteralValueVector) Close() {
	// No resources to release for literal values
}
