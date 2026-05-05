package php_var_serialization

import (
	"fmt"
)

func Serialize(value interface{}) string {

	switch v := value.(type) {
	case nil:
		return "N;"
	case bool:
		if v {
			return "b:1;"
		}
		return "b:0;"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("i:%d;", v)
	case float32, float64:
		return SerializeFloat(value)
	case string:
		return fmt.Sprintf("s:%d:\"%s\";", len(v), v)
	}

	return SerializeArray(value)
}

func UnSerialize(data string) (interface{}, error) {

	// Handle null
	if data == "N;" {
		return nil, nil
	}

	if len(data) < 4 {
		return nil, fmt.Errorf("php_var_serialization: invalid serialized data")
	}

	if data[1] != ':' && data[len(data)-1] != ';' {
		return nil, fmt.Errorf("php_var_serialization: invalid format for serialized data expected '<type>:<data:>;'")
	}

	typeIndicator := data[0]
	valuePart := data[2 : len(data)-1]

	switch typeIndicator {
	case 'i':
		return UnserializeInt(valuePart)
	case 'd':
		return UnserializeFloat(valuePart)
	case 'b':
		return UnserializeBoolean(valuePart)
	case 's', 'E':
		return UnserializeString(valuePart)
	case 'a':
		return UnserializeArray(valuePart)
	case 'O':
		return UnserializeObject(valuePart)
	}
	return nil, fmt.Errorf("undefined")
}
