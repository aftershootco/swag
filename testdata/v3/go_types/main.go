package main

import (
	"net/http"
)

// @title Go types
// @version 1.0

// Numbers covers the schema of each Go basic numeric type.
type Numbers struct {
	Int     int     `json:"int"`
	Int8    int8    `json:"int8"`
	Int16   int16   `json:"int16"`
	Int32   int32   `json:"int32"`
	Int64   int64   `json:"int64"`
	Uint    uint    `json:"uint"`
	Uint8   uint8   `json:"uint8"`
	Uint16  uint16  `json:"uint16"`
	Uint32  uint32  `json:"uint32"`
	Uint64  uint64  `json:"uint64"`
	Float32 float32 `json:"float32"`
	Float64 float64 `json:"float64"`
	// A tag still sets its own bound and format.
	Percent uint8   `json:"percent" maximum:"100"`
	Cents   int64   `json:"cents" format:"int32"`
	Counts  []int16 `json:"counts"`
}

// Ref is a struct rendered as a $ref.
type Ref struct {
	ID int `json:"id"`
}

// Optional covers required and nullable fields under --requiredByDefault and --inferNullability.
type Optional struct {
	Plain        string   `json:"plain"`
	OmitEmpty    string   `json:"omitEmpty,omitempty"`
	OmitZero     string   `json:"omitZero,omitzero"`
	ForcedReq    string   `json:"forcedReq,omitempty" validate:"required"`
	List         []string `json:"list"`
	NotNullList  []string `json:"notNullList" binding:"required,min=1" nullable:"false"`
	NullableName string   `json:"nullableName" nullable:"true"`
	NullablePtr  *Ref     `json:"nullablePtr"`
	NotNullPtr   *Ref     `json:"notNullPtr" nullable:"false"`
	OmitZeroPtr  *Ref     `json:"omitZeroPtr,omitzero"`
	NullableRef  Ref      `json:"nullableRef" nullable:"true"`
}

// @Router /numbers [get]
// @Success 200 {object} Numbers
func GetNumbers(http.ResponseWriter, *http.Request) {}

// @Router /optional [get]
// @Success 200 {object} Optional
func GetOptional(http.ResponseWriter, *http.Request) {}

// Perm has octal constants.
type Perm uint32

const (
	PermWrite Perm = 0o2
	PermRead  Perm = 0o4
	PermAll   Perm = 0777
)

// Flag has a constant above math.MaxInt64.
type Flag uint64

const (
	FlagLow  Flag = 1 << 0
	FlagHigh Flag = 1 << 63
)

// wide is an untyped constant wider than 64 bits; arithmetic on it stays exact.
const wide = 0x1_0000_0000_0000_0000_0000

// Level has a constant derived from wide, and a fractional-looking division.
type Level int

const (
	LevelLow  Level = 7 / 2
	LevelHigh Level = wide >> 60
)

// Ratio is a float enum.
type Ratio float64

const (
	RatioHalf Ratio = 0.5
	RatioFull Ratio = 1
)

// Consts uses each const-backed type.
type Consts struct {
	Perm  Perm  `json:"perm"`
	Flag  Flag  `json:"flag"`
	Level Level `json:"level"`
	Ratio Ratio `json:"ratio"`
}

// @Router /consts [get]
// @Success 200 {object} Consts
func GetConsts(http.ResponseWriter, *http.Request) {}
