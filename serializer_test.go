package php_var_serialization

import (
	"fmt"
	"math"
	"testing"
)

var integer_test_cases = []struct {
	serialized   string
	unserialized interface{}
}{
	{"i:42;", int(42)},
	{"i:-7;", int(-7)},
	{"i:0;", int(0)},
	{"i:10;", int(10)},
	{"i:999;", int(999)},
	{"i:1;", int(1)},
	{"i:-1;", -1},
	{"i:9223372036854775807;", 9223372036854775807},
	{"i:-9223372036854775808;", -9223372036854775808},
	// test int8
	{"i:0;", uint8(0)},
	{"i:0;", int8(0)},
	{"i:-7;", int8(-7)},
	{"i:42;", uint8(42)},
	{"i:42;", int8(42)},
	{fmt.Sprintf("i:%d;", math.MaxUint8), uint8(math.MaxUint8)},
	{fmt.Sprintf("i:%d;", -math.MaxInt8), int8(-math.MaxInt8)},
	// test int16
	{"i:0;", uint16(0)},
	{"i:0;", int16(0)},
	{"i:-7;", int16(-7)},
	{"i:42;", uint16(42)},
	{"i:42;", int16(42)},
	{fmt.Sprintf("i:%d;", math.MaxUint16), uint16(math.MaxUint16)},
	{fmt.Sprintf("i:%d;", -math.MaxInt16), int16(-math.MaxInt16)},
	// test int32
	{"i:0;", uint32(0)},
	{"i:0;", int32(0)},
	{"i:-7;", int32(-7)},
	{"i:42;", uint32(42)},
	{"i:42;", int32(42)},
	{fmt.Sprintf("i:%d;", math.MaxUint32), uint32(math.MaxUint32)},
	{fmt.Sprintf("i:%d;", -math.MaxInt32), int32(-math.MaxInt32)},
	// test int64
	{"i:0;", uint64(0)},
	{"i:0;", int64(0)},
	{"i:-7;", int64(-7)},
	{"i:42;", uint64(42)},
	{"i:42;", int64(42)},
	// TODO: check for possible solution, this test case causes overflow in Go, so it's commented out
	// {fmt.Sprintf("i:%d;", uint64(math.MaxUint64)), uint64(math.MaxUint64)},
	{fmt.Sprintf("i:%d;", -int64(math.MaxInt64)), int64(-math.MaxInt64)},
}

func TestSerializeNull(t *testing.T) {
	result := Serialize(nil)
	expected := "N;"
	if result != expected {
		t.Errorf("serialize(nil) = %v, want %v", result, expected)
	}
}

func TestUnserializeNull(t *testing.T) {
	result, err := UnSerialize("N;")
	if err != nil {
		t.Errorf("unserialize(\"N;\") returned error: %v", err)
		return
	}
	if result != nil {
		t.Errorf("unserialize(\"N;\") = %v, want nil", result)
	}
}

func TestSerializeBoolean(t *testing.T) {
	boolean_test_cases := []struct {
		serialized   string
		unserialized interface{}
	}{
		{"b:1;", true},
		{"b:0;", false},
	}

	for _, tc := range boolean_test_cases {
		result := Serialize(tc.unserialized)
		if result != tc.serialized {
			t.Errorf("serialize(%q) = %v, want %v", tc.unserialized, result, tc.serialized)
		}
	}
}

func TestUnserializeBoolean(t *testing.T) {
	boolean_test_cases := []struct {
		serialized   string
		unserialized interface{}
	}{
		{"b:1;", true},
		{"b:0;", false},
	}

	for _, tc := range boolean_test_cases {
		result, err := UnSerialize(tc.serialized)
		if err != nil {
			t.Errorf("unserialize(%q) returned error: %v", tc.serialized, err)
			continue
		}
		if result != tc.unserialized {
			t.Errorf("unserialize(%q) = %v, want %v", tc.serialized, result, tc.unserialized)
		}
	}
}

func TestSerializeInteger(t *testing.T) {
	for _, tc := range integer_test_cases {
		result := Serialize(tc.unserialized)
		if result != tc.serialized {
			t.Errorf("serialize(%q) = %v, want %v", tc.unserialized, result, tc.serialized)
		}
	}
}

func TestUnserializeInteger(t *testing.T) {
	for _, tc := range integer_test_cases {
		result, err := UnSerialize(tc.serialized)
		if err != nil {
			t.Errorf("unserialize(%q) returned error: %v", tc.serialized, err)
			continue
		}
		resultInt64 := result.(int64)
		expectedInt64 := fmt.Sprintf("%d", tc.unserialized)
		actualInt64 := fmt.Sprintf("%d", resultInt64)
		if actualInt64 != expectedInt64 {
			t.Errorf("unserialize(%q) = %v, want %v", tc.serialized, result, tc.unserialized)
		}
	}
}

func TestSerializeFloat(t *testing.T) {
	var float_test_cases = []struct {
		serialized   string
		unserialized interface{}
	}{
		{"d:3.14;", 3.14},
		{"d:-0.001;", -0.001},
		{"d:0;", 0.0},
		{"d:2.71828;", 2.71828},
		{"d:1.61803;", 1.61803},
		{"d:1.5;", 1.5},
		{"d:-2.5;", -2.5},
		{"d:3.4028234663853E+38;", 3.4028234663853e+38},
		{"d:-3.4028234663853E+38;", -3.4028234663853e+38},
		{"d:1.7976931348623E+308;", 1.7976931348623e+308},
		{"d:-1.7976931348623E+308;", -1.7976931348623e+308},
	}

	for i, tc := range float_test_cases {
		result := Serialize(tc.unserialized)
		if result != tc.serialized {
			t.Errorf("%d - serialize(%s) = %v, want %s", i, tc.unserialized, result, tc.serialized)
		}
	}
}

func TestUnserializeFloat(t *testing.T) {
	var float_test_cases = []struct {
		serialized   string
		unserialized interface{}
	}{
		{"d:3.140000;", 3.14},
		{"d:-0.001000;", -0.001},
		{"d:0.000000;", 0.0},
		{"d:2.718280;", 2.71828},
		{"d:1.618030;", 1.61803},
		{"d:0;", 0.0},
		{"d:1.5;", 1.5},
		{"d:-2.5;", -2.5},
		{"d:3.4028234663853E+38;", 3.4028234663853e+38},
		{"d:-3.4028234663853E+38;", -3.4028234663853e+38},
		{"d:1.7976931348623E+308;", 1.7976931348623e+308},
		{"d:-1.7976931348623E+308;", -1.7976931348623e+308},
	}
	for i, tc := range float_test_cases {
		result, err := UnSerialize(tc.serialized)
		if err != nil {
			t.Errorf("%d - unserialize(%q) returned error: %v", i, tc.serialized, err)
			continue
		}
		resultFloat64 := result.(float64)
		expectedFloat64 := tc.unserialized.(float64)
		if resultFloat64 != expectedFloat64 {
			t.Errorf("%d - unserialize(%q) = %v, want %v", i, tc.serialized, result, tc.unserialized)
		}
	}
}

func TestSerializeString(t *testing.T) {
	var string_test_cases = []struct {
		serialized   string
		unserialized interface{}
	}{
		{"s:5:\"Hello\";", "Hello"},
		{"s:0:\"\";", ""},
		{"s:11:\"Hello World\";", "Hello World"},
		{"s:3:\"php\";", "php"},
	}

	for i, tc := range string_test_cases {
		result := Serialize(tc.unserialized)
		if result != tc.serialized {
			t.Errorf("%d - serialize(%s) = %v, want %s", i, tc.unserialized, result, tc.serialized)
		}
	}
}

func TestUnserializeString(t *testing.T) {
	var string_test_cases = []struct {
		serialized   string
		unserialized interface{}
	}{
		{"s:5:\"Hello\";", "Hello"},
		{"s:0:\"\";", ""},
		{"s:11:\"Hello World\";", "Hello World"},
		{"s:3:\"php\";", "php"},
	}
	for i, tc := range string_test_cases {
		result, err := UnSerialize(tc.serialized)
		if err != nil {
			t.Errorf("%d - unserialize(%q) returned error: %v", i, tc.serialized, err)
			continue
		}
		resultStr := result.(string)
		expectedStr := tc.unserialized.(string)
		if resultStr != expectedStr {
			t.Errorf("%d - unserialize(%q) = %v, want %v", i, tc.serialized, result, tc.unserialized)
		}
	}
}

func TestUnserializeEmptyArray(t *testing.T) {
	result, err := UnSerialize("a:0:{}")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	arrayResult, ok := result.(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return a map, got %T", result)
		return
	}
	if len(arrayResult) != 0 {
		t.Errorf("unserialize returned map of length %d, want 0", len(arrayResult))
	}
}

func TestUnserializeArray(t *testing.T) {
	result, err := UnSerialize("a:2:{i:0;s:3:\"foo\";i:1;s:3:\"bar\";}")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	arrayResult, ok := result.(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return an map, got %T", result)
		return
	}
	if len(arrayResult) != 2 {
		t.Errorf("unserialize returned map of length %d, want 2", len(arrayResult))
		return
	}

	if arrayResult[int64(0)] != "foo" || arrayResult[int64(1)] != "bar" {
		t.Errorf("unserialize returned array %v, want [\"foo\", \"bar\"]", arrayResult)
	}
}

func TestUnserializeAssociativeArray(t *testing.T) {
	result, err := UnSerialize("a:2:{s:3:\"foo\";s:3:\"bar\";s:3:\"baz\";s:3:\"qux\";}")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	arrayResult, ok := result.(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return an map, got %T", result)
		return
	}
	if len(arrayResult) != 2 {
		t.Errorf("unserialize returned map of length %d, want 2", len(arrayResult))
		return
	}

	if arrayResult["foo"] != "bar" || arrayResult["baz"] != "qux" {
		t.Errorf("unserialize returned array %v, want [\"foo\": \"bar\", \"baz\": \"qux\"]", arrayResult)
	}
}

func TestUnserializeNestedAssociativeArray(t *testing.T) {
	result, err := UnSerialize("a:1:{s:4:\"vxyz\";a:2:{s:3:\"foo\";s:3:\"bar\";s:3:\"baz\";s:3:\"qux\";}}")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	arrayResult, ok := result.(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return an map, got %T", result)
		return
	}
	if len(arrayResult) != 1 {
		t.Errorf("unserialize returned map of length %d, want 1", len(arrayResult))
		return
	}

	if arrayResult["vxyz"].(map[interface{}]interface{})["foo"] != "bar" || arrayResult["vxyz"].(map[interface{}]interface{})["baz"] != "qux" {
		t.Errorf("unserialize returned array %v, want [\"foo\": \"bar\", \"baz\": \"qux\"]", arrayResult)
	}
}

func TestUnserializeSeveralNestedAssociativeArrays(t *testing.T) {
	result, err := UnSerialize("a:1:{s:1:\"a\";a:1:{s:1:\"b\";a:1:{s:1:\"c\";s:1:\"d\";}}}")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	arrayResult, ok := result.(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return an map, got %T", result)
		return
	}
	if len(arrayResult) != 1 {
		t.Errorf("unserialize returned map of length %d, want 1", len(arrayResult))
		return
	}

	subA, _ := arrayResult["a"].(map[interface{}]interface{})
	subB, _ := subA["b"].(map[interface{}]interface{})
	if subB["c"] != "d" {
		t.Errorf("unserialize returned array %#v, want [\"a\": [\"b\": [\"c\": \"d\"]]]", arrayResult)
	}
}

func TestUnserializeNestedArray(t *testing.T) {
	result, err := UnSerialize("a:2:{i:0;a:2:{s:1:\"a\";i:1;s:1:\"b\";i:2;}i:1;s:3:\"end\";}")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	arrayResult, ok := result.(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return an map, got %T", result)
		return
	}
	if len(arrayResult) != 2 {
		t.Errorf("unserialize returned map of length %d, want 2", len(arrayResult))
		return
	}

	nestedArray, ok := arrayResult[int64(0)].(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return a nested map, got %T", arrayResult[int64(0)])
		return
	}
	if len(nestedArray) != 2 {
		t.Errorf("unserialize returned nested map of length %d, want 2", len(nestedArray))
		return
	}

	if nestedArray["a"] != int64(1) || nestedArray["b"] != int64(2) {
		t.Errorf("unserialize returned nested array %v, want [\"a\":1, \"b\":2]", nestedArray)
	}

	if arrayResult[int64(1)] != "end" {
		t.Errorf("unserialize returned array %v, want [\"end\"]", arrayResult[int64(1)])
	}
}

func TestSerializeSimpleArray(t *testing.T) {
	simpleArray := []int{1, 2, 3}
	result := Serialize(simpleArray)
	expected := "a:3:{i:0;i:1;i:1;i:2;i:2;i:3;}"
	if result != expected {
		t.Errorf("serialize(%v) = %v, want %v", simpleArray, result, expected)
	}
}

func TestSerializeMapArray(t *testing.T) {
	mapArray := map[string]int{"a": 1, "b": 2}
	result := Serialize(mapArray)
	// Note: The order of map serialization may vary
	expected1 := "a:2:{s:1:\"a\";i:1;s:1:\"b\";i:2;}"
	expected2 := "a:2:{s:1:\"b\";i:2;s:1:\"a\";i:1;}"
	if result != expected1 && result != expected2 {
		t.Errorf("serialize(%v) = %v, want %v or %v", mapArray, result, expected1, expected2)
	}
}

func TestUnserializeEnum(t *testing.T) {
	result, err := UnSerialize("E:15:\"UserRoles:Admin\";")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	resultStr, ok := result.(string)
	if !ok {
		t.Errorf("unserialize did not return a string, got %T", result)
		return
	}
	expected := "UserRoles:Admin"
	if resultStr != expected {
		t.Errorf("unserialize returned %v, want %v", resultStr, expected)
	}
}

func TestUnserializeObject(t *testing.T) {
	result, err := UnSerialize("O:8:\"stdClass\":1:{s:3:\"foo\";s:3:\"bar\";}")
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	objectResult, ok := result.(map[string]interface{})
	if !ok {
		t.Errorf("unserialize did not return a map, got %T", result)
		return
	}
	if len(objectResult) != 2 {
		t.Errorf("unserialize returned map of length %d, want 2", len(objectResult))
		return
	}

	if objectResult["__className"] != "stdClass" {
		t.Errorf("unserialize returned object %v, want {\"foo\": \"bar\"}", objectResult)
	}

	if objectResult["foo"] != "bar" {
		t.Errorf("unserialize returned object %v, want {\"foo\": \"bar\"}", objectResult)
	}
}

func TestUnserializeArrayImgData(t *testing.T) {
	result, err := UnSerialize(`a:5:{s:5:"width";i:900;s:6:"height";i:600;s:4:"file";s:17:"2016/01/fsm16.jpg";s:5:"sizes";a:6:{s:9:"thumbnail";a:4:{s:4:"file";s:17:"fsm16-150x150.jpg";s:5:"width";i:150;s:6:"height";i:150;s:9:"mime-type";s:10:"image/jpeg";}s:6:"medium";a:4:{s:4:"file";s:17:"fsm16-300x200.jpg";s:5:"width";i:300;s:6:"height";i:200;s:9:"mime-type";s:10:"image/jpeg";}s:22:"mapasdevista-thumbnail";a:4:{s:4:"file";s:17:"fsm16-270x203.jpg";s:5:"width";i:270;s:6:"height";i:203;s:9:"mime-type";s:10:"image/jpeg";}s:9:"highlight";a:4:{s:4:"file";s:17:"fsm16-500x320.jpg";s:5:"width";i:500;s:6:"height";i:320;s:9:"mime-type";s:10:"image/jpeg";}s:13:"small-feature";a:4:{s:4:"file";s:17:"fsm16-330x220.jpg";s:5:"width";i:330;s:6:"height";i:220;s:9:"mime-type";s:10:"image/jpeg";}s:16:"highlight-single";a:4:{s:4:"file";s:17:"fsm16-686x400.jpg";s:5:"width";i:686;s:6:"height";i:400;s:9:"mime-type";s:10:"image/jpeg";}}s:10:"image_meta";a:11:{s:8:"aperture";i:0;s:6:"credit";s:0:"";s:6:"camera";s:0:"";s:7:"caption";s:0:"";s:17:"created_timestamp";i:0;s:9:"copyright";s:0:"";s:12:"focal_length";i:0;s:3:"iso";i:0;s:13:"shutter_speed";i:0;s:5:"title";s:0:"";s:11:"orientation";i:0;}}`)
	if err != nil {
		t.Errorf("unserialize returned error: %v", err)
		return
	}
	result, ok := result.(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return a map, got %T", result)
		return
	}

	arrayResult, ok := (result).(map[interface{}]interface{})
	if !ok {
		t.Errorf("unserialize did not return a map, got %T", result)
		return
	}
	if len(arrayResult) != 5 {
		t.Errorf("unserialize returned map of length %d, want 5", len(arrayResult))
		return
	}
	if len(arrayResult["sizes"].(map[interface{}]interface{})) != 6 {
		t.Errorf("unserialize returned map of length %d, want 6", len(arrayResult["sizes"].(map[interface{}]interface{})))
		return
	}
}
