# Code Execution Example

This example demonstrates the CodeNode feature in ML-Graph, which allows you to execute code dynamically within your workflow graphs.

## Features Demonstrated

1. **Basic Calculation**: Mathematical operations on arrays of numbers
2. **Data Processing**: Text analysis and statistics
3. **Conditional Logic**: Grade calculation with conditional branching
4. **Dynamic Code Generation**: Generate and execute code based on runtime parameters
5. **Integration**: Combining code execution with other ML-Graph nodes

## Running the Example

```bash
go run main.go
```

## Security Considerations

The CodeNode runs code in a sandboxed environment with:
- Process isolation
- Resource limits (memory, CPU, file size)
- No network access by default
- Restricted file system access
- Timeout protection

## Code Execution Workflow

1. **Input**: Data is passed to the code via JSON through stdin
2. **Execution**: Code runs in an isolated process with configured limits
3. **Output**: Results are captured from stdout (JSON) or stderr (errors)
4. **Large Outputs**: Automatically written to files if they exceed size limits

## Example Code Node

```go
codeNode := mlgraph.NewCodeNode("calculator", "go")
codeNode.SetCode(`
    a := input["a"].(float64)
    b := input["b"].(float64)
    return map[string]interface{}{
        "sum": a + b,
        "product": a * b,
    }, nil
`)
codeNode.InputKey = "calc_input"
codeNode.OutputKey = "calc_result"
```

## Supported Languages

Currently supported:
- **Go**: Full support with compilation and execution

Coming soon:
- **Python**: Interpreted execution
- **JavaScript**: Node.js or Deno runtime

## Configuration Options

- `Timeout`: Maximum execution time
- `MaxOutputSize`: Limit output data size
- `MemoryLimit`: Maximum memory usage
- `CPULimit`: Maximum CPU time
- `EnableNetwork`: Allow network access
- `EnableFileWrite`: Allow writing to work directory
- `Environment`: Pass environment variables

## Error Handling

The CodeNode handles various error scenarios:
- Compilation errors (for compiled languages)
- Runtime errors and panics
- Timeout exceeded
- Resource limits exceeded
- Invalid input/output format

All errors are captured and returned in the execution result.