package php_var_serialization

import (
	"fmt"
	"strconv"
	"strings"
)

func UnserializeInt(data string) (int64, error) {
	num, err := strconv.ParseInt(data, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("php_var_serialization: invalid integer format: %v", err)
	}
	return num, nil
}

func UnserializeFloat(data string) (float64, error) {
	num, err := strconv.ParseFloat(data, 64)
	if err != nil {
		return 0.0, fmt.Errorf("php_var_serialization: invalid float format: %v", err)
	}
	return num, nil
}

func UnserializeBoolean(data string) (bool, error) {
	val := false
	if data == "1" {
		val = true
	}
	return val, nil
}

func UnserializeString(data string) (string, error) {
	// split by first colon to get length and string
	stringParts := strings.SplitN(data, ":", 2)

	// check is sane
	if len(stringParts) != 2 {
		return "", fmt.Errorf("php_var_serialization: invalid string format")
	}

	// get and verify length
	length, err := strconv.Atoi(stringParts[0])
	if err != nil {
		return "", fmt.Errorf("php_var_serialization: invalid string length: %v", err)
	}

	// get and verify string content
	strPart := strings.Trim(stringParts[1], "\"")
	if len(strPart) != length {
		return "", fmt.Errorf("php_var_serialization: string length mismatch, expected %d, got %d", length, len(strPart))
	}

	return strPart, nil
}

func UnserializeObject(data string) (map[string]interface{}, error) {
	// split by first colon to get class name length and rest
	objectParts := strings.SplitN(data, ":", 2)

	// check is sane
	if len(objectParts) != 2 {
		return nil, fmt.Errorf("php_var_serialization: invalid object format")
	}
	classNameLength, err := strconv.Atoi(objectParts[0])
	if err != nil {
		return nil, fmt.Errorf("php_var_serialization: invalid class name length: %v", err)
	}

	// get class name and verify length
	classNamePart := strings.Trim(objectParts[1], "\"")
	if len(classNamePart) < classNameLength {
		return nil, fmt.Errorf("php_var_serialization: class name length mismatch, expected %d, got %d", classNameLength, len(classNamePart))
	}
	className := classNamePart[:classNameLength]

	// get object properties part
	propertiesPart := classNamePart[classNameLength+2:] // +2 to skip the '":' after class name

	// unserialize properties as an array
	properties, err := UnserializeArray(propertiesPart)
	if err != nil {
		return nil, fmt.Errorf("php_var_serialization: failed to unserialize object properties: %v", err)
	}

	// create result map with class name and properties
	result := make(map[string]interface{})
	result["__className"] = className
	for k, v := range properties {
		if keyStr, ok := k.(string); ok {
			result[keyStr] = v
		}
	}

	return result, nil
}

func UnserializeArray(data string) (map[interface{}]interface{}, error) {
	// split by first colon to get length and string
	arrayParts := strings.SplitN(data, ":", 2)

	// check is sane
	if len(arrayParts) != 2 {
		return nil, fmt.Errorf("php_var_serialization: invalid string format")
	}

	arrayLength, err := strconv.Atoi(arrayParts[0])
	if err != nil {
		return nil, fmt.Errorf("php_var_serialization: invalid array length: %v", err)
	}

	unserializedArray := make(map[interface{}]interface{})

	if arrayLength == 0 {
		return unserializedArray, nil
	}

	// get array content respecting nested arrays
	arrayContentParts := []string{}
	bracesCount := 0
	currentPart := ""
	for i := 0; i < len(arrayParts[1]); i++ {
		if arrayParts[1][i] == '{' {
			bracesCount++
			if bracesCount > 1 {
				currentPart += "{"
			}
			continue
		}

		if arrayParts[1][i] == '}' {
			bracesCount--
			if bracesCount > 1 {
				currentPart += "}"
			} else if bracesCount == 1 {
				// found the end of a top level array value
				arrayContentParts = append(arrayContentParts, currentPart+"}")
				currentPart = ""
			}
			continue
		}

		currentPart += string(arrayParts[1][i])

		// check if we reached the end of a serialized value
		if arrayParts[1][i] == ';' && bracesCount == 1 {
			arrayContentParts = append(arrayContentParts, currentPart)
			currentPart = ""
		}
	}

	if len(arrayContentParts) != (arrayLength * 2) {
		return nil, fmt.Errorf("invalid array content: %d, expected %d", len(arrayContentParts), (arrayLength * 2))
	}

	// parse key-value pairs
	for i := 0; i < len(arrayContentParts); i += 2 {
		key, _ := UnSerialize(arrayContentParts[i])
		val, _ := UnSerialize(arrayContentParts[i+1])
		unserializedArray[key] = val
	}
	return unserializedArray, nil
}
