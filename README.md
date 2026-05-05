# A Go Package for PHP Serialization/Unserialization

This package was created to facilitate the migration of PHP websites and applications, primarily handling the unserialization of data coming from these systems. It brings the PHP serialize and unserialize functions
 to the golang.

## Installation

```bash
go get github.com/gjantsch/php_var_serialization
```

## Usage

### Serialization

```go
import "github.com/gjantsch/php_var_serialization"

// Serialize a value to PHP format
data := map[string]interface{}{
    "name": "John",
    "age": 30,
}
serialized := Serialize(data)
fmt.Printf("Serialized %v", serialized)
```

### Unserialization

```go
import "github.com/gjantsch/php_var_serialization"

// Unserialize PHP data
phpData := `a:2:{s:4:"name";s:4:"John";s:3:"age";i:30;}`
result, err := UnSerialize(phpData)
if err != nil {
    // Handle error
}
```

## Serialization Capabilities

This package currently handles the serialization of the following Go types:

- `nil` values
- Boolean values
- Integers (serialized as PHP integers)
- Floats (serialized as PHP floats)
- Strings
- Maps (serialized as PHP arrays)
- Arrays and slices (serialized as PHP arrays)

### Serialization Limitations

- **No struct serialization**: Go structs are not currently supported. You must convert structs to maps before serialization.
- **Type preservation**: Complex Go types may not preserve their original type information after serialization and unserialization.

## Unserialization Capabilities

This package can unserialize PHP-serialized data with the following type mappings:

| PHP Type | Go Type |
|----------|---------|
| Integer | `int64` |
| Float/Double | `float64` |
| String | `string` |
| Boolean | `bool` |
| Null | `nil` |
| Array (associative) | `map[interface{}]interface{}` |
| Array (indexed) | `map[interface{}]interface{}` |
| Object | `map[string]interface{}` |
| Enum | `string` |

### Unserialization Limitations

- **All integers as int64**: PHP integers are always unserialized as `int64`, regardless of their original size.
- **All floats as float64**: PHP floats and doubles are always unserialized as `float64`.
- **Objects as maps**: PHP objects lose their class information and are converted to maps with string keys.
- **Arrays as maps**: All PHP arrays (both indexed and associative) are unserialized as maps, not Go slices.
- **No custom class handling**: Custom PHP classes cannot be reconstructed as Go types; they become generic maps.

## Known Issues and Constraints

- PHP references are not currently supported
- Circular references may cause issues
- Binary strings may not be handled correctly in all cases
- The package has not been extensively tested in production environments for serialization operations

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.
