package php_var_serialization

import (
	"fmt"
	"math"
	"reflect"
	"strings"
)

func SerializeFloat(value interface{}) string {
	f := value.(float64)

	if f == 0.0 {
		return "d:0;"
	}

	serialized := fmt.Sprintf("d:%g;", f)
	if math.Abs(f) > 1e+14 {
		serialized = fmt.Sprintf("d:%.14e;", f)
	}
	serialized = strings.Replace(serialized, "0e", "E", 1)
	serialized = strings.Replace(serialized, "e", "E", 1)
	return serialized
}

func SerializeArray(value interface{}) string {
	// handle arrays and slices
	t := reflect.TypeOf(value)
	v := reflect.ValueOf(value)
	if t.Kind() == reflect.Array || t.Kind() == reflect.Slice {
		serializedArray := ""
		for i := 0; i < v.Len(); i++ {
			serializedArray += Serialize(i)
			serializedArray += Serialize(v.Index(i).Interface())
		}
		return fmt.Sprintf("a:%d:{%s}", v.Len(), serializedArray)
	}

	if t.Kind() == reflect.Map {
		serializedMap := ""
		keys := v.MapKeys()
		for _, key := range keys {
			serializedMap += Serialize(key.Interface())
			serializedMap += Serialize(v.MapIndex(key).Interface())
		}
		return fmt.Sprintf("a:%d:{%s}", len(keys), serializedMap)
	}

	return ""
}
