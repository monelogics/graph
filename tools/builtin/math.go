package builtin

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"

	"github.com/monelogics/ml-graph/tools"
)

// Calculator provides basic arithmetic operations
func Calculator() *tools.ToolBuilder {
	return tools.NewToolBuilder("calculator").
		Description("Performs basic arithmetic calculations").
		Category("math").
		Tags("calculator", "arithmetic", "math").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			operation, ok := args["operation"].(string)
			if !ok {
				return nil, fmt.Errorf("operation must be a string")
			}

			a, ok := args["a"].(float64)
			if !ok {
				return nil, fmt.Errorf("a must be a number")
			}

			b, ok := args["b"].(float64)
			if !ok {
				return nil, fmt.Errorf("b must be a number")
			}

			switch operation {
			case "add":
				return a + b, nil
			case "subtract":
				return a - b, nil
			case "multiply":
				return a * b, nil
			case "divide":
				if b == 0 {
					return nil, fmt.Errorf("division by zero")
				}
				return a / b, nil
			case "power":
				return math.Pow(a, b), nil
			case "modulo":
				if b == 0 {
					return nil, fmt.Errorf("modulo by zero")
				}
				return math.Mod(a, b), nil
			case "max":
				return math.Max(a, b), nil
			case "min":
				return math.Min(a, b), nil
			default:
				return nil, fmt.Errorf("unsupported operation: %s", operation)
			}
		}).
		StringParameter("operation", "The arithmetic operation to perform").
		Enum("add", "subtract", "multiply", "divide", "power", "modulo", "max", "min").
		Required().Add().
		NumberParameter("a", "The first number").Required().Add().
		NumberParameter("b", "The second number").Required().Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("number", "The result of the arithmetic operation").
		Example("Addition", "Add two numbers", map[string]interface{}{
			"operation": "add",
			"a":         5.0,
			"b":         3.0,
		}, 8.0).
		Example("Power", "Calculate power", map[string]interface{}{
			"operation": "power",
			"a":         2.0,
			"b":         3.0,
		}, 8.0)
}

// MathFunctions provides advanced mathematical functions
func MathFunctions() *tools.ToolBuilder {
	return tools.NewToolBuilder("math_functions").
		Description("Provides advanced mathematical functions").
		Category("math").
		Tags("math", "functions", "trigonometry", "logarithm").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			function, ok := args["function"].(string)
			if !ok {
				return nil, fmt.Errorf("function must be a string")
			}

			x, ok := args["x"].(float64)
			if !ok {
				return nil, fmt.Errorf("x must be a number")
			}

			switch function {
			case "sin":
				return math.Sin(x), nil
			case "cos":
				return math.Cos(x), nil
			case "tan":
				return math.Tan(x), nil
			case "asin":
				if x < -1 || x > 1 {
					return nil, fmt.Errorf("asin input must be between -1 and 1")
				}
				return math.Asin(x), nil
			case "acos":
				if x < -1 || x > 1 {
					return nil, fmt.Errorf("acos input must be between -1 and 1")
				}
				return math.Acos(x), nil
			case "atan":
				return math.Atan(x), nil
			case "sinh":
				return math.Sinh(x), nil
			case "cosh":
				return math.Cosh(x), nil
			case "tanh":
				return math.Tanh(x), nil
			case "ln":
				if x <= 0 {
					return nil, fmt.Errorf("natural log input must be positive")
				}
				return math.Log(x), nil
			case "log10":
				if x <= 0 {
					return nil, fmt.Errorf("log10 input must be positive")
				}
				return math.Log10(x), nil
			case "log2":
				if x <= 0 {
					return nil, fmt.Errorf("log2 input must be positive")
				}
				return math.Log2(x), nil
			case "exp":
				return math.Exp(x), nil
			case "sqrt":
				if x < 0 {
					return nil, fmt.Errorf("square root input cannot be negative")
				}
				return math.Sqrt(x), nil
			case "abs":
				return math.Abs(x), nil
			case "ceil":
				return math.Ceil(x), nil
			case "floor":
				return math.Floor(x), nil
			case "round":
				return math.Round(x), nil
			case "factorial":
				if x < 0 || x != math.Floor(x) {
					return nil, fmt.Errorf("factorial input must be a non-negative integer")
				}
				return factorial(int(x)), nil
			default:
				return nil, fmt.Errorf("unsupported function: %s", function)
			}
		}).
		StringParameter("function", "The mathematical function to apply").
		Enum("sin", "cos", "tan", "asin", "acos", "atan", "sinh", "cosh", "tanh",
			"ln", "log10", "log2", "exp", "sqrt", "abs", "ceil", "floor", "round", "factorial").
		Required().Add().
		NumberParameter("x", "The input value").Required().Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("number", "The result of the mathematical function").
		Example("Sine", "Calculate sine of pi/2", map[string]interface{}{
			"function": "sin",
			"x":        math.Pi / 2,
		}, 1.0).
		Example("Square Root", "Calculate square root", map[string]interface{}{
			"function": "sqrt",
			"x":        16.0,
		}, 4.0)
}

// Statistics provides statistical calculations
func Statistics() *tools.ToolBuilder {
	return tools.NewToolBuilder("statistics").
		Description("Calculates statistical measures for arrays of numbers").
		Category("math").
		Tags("statistics", "math", "analysis", "data").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			numbersArg, ok := args["numbers"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("numbers must be an array")
			}

			if len(numbersArg) == 0 {
				return nil, fmt.Errorf("numbers array cannot be empty")
			}

			// Convert to float64 slice
			numbers := make([]float64, len(numbersArg))
			for i, n := range numbersArg {
				if num, ok := n.(float64); ok {
					numbers[i] = num
				} else {
					return nil, fmt.Errorf("all elements must be numbers")
				}
			}

			// Calculate statistics
			sum := 0.0
			for _, n := range numbers {
				sum += n
			}
			mean := sum / float64(len(numbers))

			// Sort for median and percentiles
			sorted := make([]float64, len(numbers))
			copy(sorted, numbers)
			sort.Float64s(sorted)

			var median float64
			n := len(sorted)
			if n%2 == 0 {
				median = (sorted[n/2-1] + sorted[n/2]) / 2
			} else {
				median = sorted[n/2]
			}

			// Variance and standard deviation
			var variance float64
			for _, n := range numbers {
				variance += math.Pow(n-mean, 2)
			}
			variance /= float64(len(numbers))
			stdDev := math.Sqrt(variance)

			min := sorted[0]
			max := sorted[len(sorted)-1]

			// Quartiles
			q1 := percentile(sorted, 25)
			q3 := percentile(sorted, 75)

			return map[string]interface{}{
				"count":      len(numbers),
				"sum":        sum,
				"mean":       mean,
				"median":     median,
				"min":        min,
				"max":        max,
				"range":      max - min,
				"variance":   variance,
				"std_dev":    stdDev,
				"q1":         q1,
				"q3":         q3,
				"iqr":        q3 - q1,
			}, nil
		}).
		ArrayParameter("numbers", "Array of numbers to analyze", tools.ParameterDefinition{
			Type: "number",
		}).Required().Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("object", "Statistical measures").
		Example("Calculate Stats", "Get statistics for a dataset", map[string]interface{}{
			"numbers": []interface{}{1.0, 2.0, 3.0, 4.0, 5.0},
		}, map[string]interface{}{
			"mean":   3.0,
			"median": 3.0,
			"min":    1.0,
			"max":    5.0,
		})
}

// RandomNumber generates random numbers
func RandomNumber() *tools.ToolBuilder {
	return tools.NewToolBuilder("random_number").
		Description("Generates random numbers").
		Category("math").
		Tags("random", "number", "generator").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			// Seed the random number generator
			rand.Seed(time.Now().UnixNano())

			min := 0.0
			if m, ok := args["min"].(float64); ok {
				min = m
			}

			max := 1.0
			if m, ok := args["max"].(float64); ok {
				max = m
			}

			if min >= max {
				return nil, fmt.Errorf("min must be less than max")
			}

			isInteger := false
			if i, ok := args["integer"].(bool); ok {
				isInteger = i
			}

			if isInteger {
				// Generate random integer
				minInt := int(min)
				maxInt := int(max)
				return float64(rand.Intn(maxInt-minInt+1) + minInt), nil
			} else {
				// Generate random float
				return min + rand.Float64()*(max-min), nil
			}
		}).
		NumberParameter("min", "Minimum value").Default(0.0).Add().
		NumberParameter("max", "Maximum value").Default(1.0).Add().
		BooleanParameter("integer", "Generate integer instead of float").Default(false).Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("number", "Random number").
		Example("Random Float", "Generate random float between 0 and 1", map[string]interface{}{
			"min": 0.0,
			"max": 1.0,
		}, 0.42).
		Example("Random Integer", "Generate random integer", map[string]interface{}{
			"min":     1.0,
			"max":     10.0,
			"integer": true,
		}, 7.0)
}

// NumberConverter converts between number formats
func NumberConverter() *tools.ToolBuilder {
	return tools.NewToolBuilder("number_converter").
		Description("Converts numbers between different formats and bases").
		Category("math").
		Tags("number", "conversion", "base", "format").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			operation, ok := args["operation"].(string)
			if !ok {
				return nil, fmt.Errorf("operation must be a string")
			}

			switch operation {
			case "to_binary":
				num, ok := args["number"].(float64)
				if !ok {
					return nil, fmt.Errorf("number must be a number")
				}
				return fmt.Sprintf("%b", int64(num)), nil

			case "to_hex":
				num, ok := args["number"].(float64)
				if !ok {
					return nil, fmt.Errorf("number must be a number")
				}
				return fmt.Sprintf("%x", int64(num)), nil

			case "to_octal":
				num, ok := args["number"].(float64)
				if !ok {
					return nil, fmt.Errorf("number must be a number")
				}
				return fmt.Sprintf("%o", int64(num)), nil

			case "degrees_to_radians":
				degrees, ok := args["degrees"].(float64)
				if !ok {
					return nil, fmt.Errorf("degrees must be a number")
				}
				return degrees * math.Pi / 180, nil

			case "radians_to_degrees":
				radians, ok := args["radians"].(float64)
				if !ok {
					return nil, fmt.Errorf("radians must be a number")
				}
				return radians * 180 / math.Pi, nil

			case "celsius_to_fahrenheit":
				celsius, ok := args["celsius"].(float64)
				if !ok {
					return nil, fmt.Errorf("celsius must be a number")
				}
				return celsius*9/5 + 32, nil

			case "fahrenheit_to_celsius":
				fahrenheit, ok := args["fahrenheit"].(float64)
				if !ok {
					return nil, fmt.Errorf("fahrenheit must be a number")
				}
				return (fahrenheit - 32) * 5 / 9, nil

			default:
				return nil, fmt.Errorf("unsupported operation: %s", operation)
			}
		}).
		StringParameter("operation", "The conversion operation").
		Enum("to_binary", "to_hex", "to_octal", "degrees_to_radians", "radians_to_degrees",
			"celsius_to_fahrenheit", "fahrenheit_to_celsius").
		Required().Add().
		NumberParameter("number", "Number to convert (for base conversions)").Add().
		NumberParameter("degrees", "Degrees to convert to radians").Add().
		NumberParameter("radians", "Radians to convert to degrees").Add().
		NumberParameter("celsius", "Celsius temperature to convert").Add().
		NumberParameter("fahrenheit", "Fahrenheit temperature to convert").Add().
		Capability(tools.CapabilityReadOnly).
		ReturnSchema("string", "Converted value").
		Example("To Binary", "Convert number to binary", map[string]interface{}{
			"operation": "to_binary",
			"number":    10.0,
		}, "1010").
		Example("Temperature", "Convert Celsius to Fahrenheit", map[string]interface{}{
			"operation": "celsius_to_fahrenheit",
			"celsius":   0.0,
		}, 32.0)
}

// Helper functions

func factorial(n int) float64 {
	if n <= 1 {
		return 1
	}
	result := 1.0
	for i := 2; i <= n; i++ {
		result *= float64(i)
	}
	return result
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}

	index := p / 100 * float64(len(sorted)-1)
	if index == math.Floor(index) {
		return sorted[int(index)]
	}

	lower := int(math.Floor(index))
	upper := int(math.Ceil(index))
	weight := index - math.Floor(index)

	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

// RegisterMathTools registers all math-related tools
func RegisterMathTools() error {
	tools := []*tools.ToolBuilder{
		Calculator(),
		MathFunctions(),
		Statistics(),
		RandomNumber(),
		NumberConverter(),
	}

	for _, tool := range tools {
		if err := tool.Register(); err != nil {
			return fmt.Errorf("failed to register math tool: %w", err)
		}
	}

	return nil
}