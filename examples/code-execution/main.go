package main

import (
	"context"
	"fmt"
	"log"

	mlgraph "github.com/monelogics/ml-graph"
)

func main() {
	fmt.Println("🚀 ML-Graph Code Execution Demo")
	fmt.Println("================================")
	fmt.Println()

	// Run different code execution scenarios
	scenarios := []func(){
		demoBasicCalculation,
		demoDataProcessing,
		demoConditionalLogic,
		demoDynamicCode,
		demoWithLLM,
	}

	for _, scenario := range scenarios {
		scenario()
		fmt.Println()
	}
}

// demoBasicCalculation shows simple mathematical calculations
func demoBasicCalculation() {
	fmt.Println("📊 Demo 1: Basic Calculation")
	fmt.Println("----------------------------")

	// Create a graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Start node
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// Code node for calculation
	calcNode := mlgraph.NewCodeNode("calculator", "go")
	calcNode.SetCode(`
		// Extract numbers from input
		numbers := input["numbers"].([]interface{})
		
		// Calculate sum, average, min, max
		sum := 0.0
		min := numbers[0].(float64)
		max := numbers[0].(float64)
		
		for _, n := range numbers {
			num := n.(float64)
			sum += num
			if num < min {
				min = num
			}
			if num > max {
				max = num
			}
		}
		
		avg := sum / float64(len(numbers))
		
		return map[string]interface{}{
			"sum": sum,
			"average": avg,
			"min": min,
			"max": max,
			"count": len(numbers),
		}, nil
	`)
	calcNode.InputKey = "data"
	calcNode.OutputKey = "stats"
	graph.AddNode("calculator", calcNode)

	// Result display node
	displayNode := mlgraph.NewFunctionNode("display", func(ctx context.Context, state *mlgraph.State) error {
		result, _ := state.Get("stats")
		execResult := result.(*mlgraph.CodeExecutionResult)
		
		if execResult.Error != "" {
			fmt.Printf("❌ Error: %s\n", execResult.Error)
			return nil
		}
		
		stats := execResult.Output.(map[string]interface{})
		fmt.Printf("✅ Statistics calculated:\n")
		fmt.Printf("   Sum: %.2f\n", stats["sum"])
		fmt.Printf("   Average: %.2f\n", stats["average"])
		fmt.Printf("   Min: %.2f\n", stats["min"])
		fmt.Printf("   Max: %.2f\n", stats["max"])
		fmt.Printf("   Count: %.0f\n", stats["count"])
		
		return nil
	})
	graph.AddNode("display", displayNode)

	// End node
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect nodes
	graph.AddEdge("start", "calculator", 1.0)
	graph.AddEdge("calculator", "display", 1.0)
	graph.AddEdge("display", "end", 1.0)

	// Create executor
	executor := mlgraph.NewExecutor(graph, mlgraph.DefaultExecutorConfig())

	// Set initial state
	state := mlgraph.NewState()
	state.Set("data", map[string]interface{}{
		"numbers": []interface{}{10.0, 25.0, 30.0, 15.0, 20.0},
	})
	executor.SetState(state)

	// Run the graph
	ctx := context.Background()
	if _, err := executor.Run(ctx, "start"); err != nil {
		log.Printf("Error: %v", err)
	}
}

// demoDataProcessing shows text/data processing
func demoDataProcessing() {
	fmt.Println("📝 Demo 2: Data Processing")
	fmt.Println("--------------------------")

	// Create a graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Start node
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// Code node for text processing
	processNode := mlgraph.NewCodeNode("processor", "go")
	processNode.SetCode(`
		text := input["text"].(string)
		
		// Count words
		words := strings.Fields(text)
		wordCount := len(words)
		
		// Count sentences (simple approximation)
		sentenceCount := 0
		for _, char := range text {
			if char == '.' || char == '!' || char == '?' {
				sentenceCount++
			}
		}
		
		// Find unique words
		uniqueWords := make(map[string]bool)
		for _, word := range words {
			uniqueWords[strings.ToLower(word)] = true
		}
		
		// Calculate average word length
		totalLength := 0
		for _, word := range words {
			totalLength += len(word)
		}
		avgWordLength := float64(totalLength) / float64(wordCount)
		
		return map[string]interface{}{
			"word_count": wordCount,
			"sentence_count": sentenceCount,
			"unique_words": len(uniqueWords),
			"avg_word_length": avgWordLength,
			"char_count": len(text),
		}, nil
	`)
	processNode.InputKey = "document"
	processNode.OutputKey = "analysis"
	graph.AddNode("processor", processNode)

	// Display results
	displayNode := mlgraph.NewFunctionNode("display", func(ctx context.Context, state *mlgraph.State) error {
		result, _ := state.Get("analysis")
		execResult := result.(*mlgraph.CodeExecutionResult)
		
		if execResult.Error != "" {
			fmt.Printf("❌ Error: %s\n", execResult.Error)
			return nil
		}
		
		analysis := execResult.Output.(map[string]interface{})
		fmt.Printf("✅ Text Analysis:\n")
		fmt.Printf("   Words: %.0f\n", analysis["word_count"])
		fmt.Printf("   Sentences: %.0f\n", analysis["sentence_count"])
		fmt.Printf("   Unique words: %.0f\n", analysis["unique_words"])
		fmt.Printf("   Avg word length: %.2f\n", analysis["avg_word_length"])
		fmt.Printf("   Characters: %.0f\n", analysis["char_count"])
		
		return nil
	})
	graph.AddNode("display", displayNode)

	// End node
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect nodes
	graph.AddEdge("start", "processor", 1.0)
	graph.AddEdge("processor", "display", 1.0)
	graph.AddEdge("display", "end", 1.0)

	// Create executor
	executor := mlgraph.NewExecutor(graph, mlgraph.DefaultExecutorConfig())

	// Set initial state with sample text
	state := mlgraph.NewState()
	state.Set("document", map[string]interface{}{
		"text": "ML-Graph is a powerful library for building AI workflows. It supports multiple node types including code execution. This enables dynamic computation within your graphs!",
	})
	executor.SetState(state)

	// Run the graph
	ctx := context.Background()
	if _, err := executor.Run(ctx, "start"); err != nil {
		log.Printf("Error: %v", err)
	}
}

// demoConditionalLogic shows conditional code execution
func demoConditionalLogic() {
	fmt.Println("🔀 Demo 3: Conditional Logic")
	fmt.Println("-----------------------------")

	// Create a graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Start node
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// Code node with conditional logic
	gradeNode := mlgraph.NewCodeNode("grader", "go")
	gradeNode.SetCode(`
		score := input["score"].(float64)
		name := input["name"].(string)
		
		var grade string
		var passed bool
		var message string
		
		switch {
		case score >= 90:
			grade = "A"
			passed = true
			message = "Excellent work!"
		case score >= 80:
			grade = "B"
			passed = true
			message = "Good job!"
		case score >= 70:
			grade = "C"
			passed = true
			message = "Satisfactory"
		case score >= 60:
			grade = "D"
			passed = false
			message = "Needs improvement"
		default:
			grade = "F"
			passed = false
			message = "Please retry"
		}
		
		return map[string]interface{}{
			"student": name,
			"score": score,
			"grade": grade,
			"passed": passed,
			"message": message,
		}, nil
	`)
	gradeNode.InputKey = "student_data"
	gradeNode.OutputKey = "grade_result"
	graph.AddNode("grader", gradeNode)

	// Display results
	displayNode := mlgraph.NewFunctionNode("display", func(ctx context.Context, state *mlgraph.State) error {
		result, _ := state.Get("grade_result")
		execResult := result.(*mlgraph.CodeExecutionResult)
		
		if execResult.Error != "" {
			fmt.Printf("❌ Error: %s\n", execResult.Error)
			return nil
		}
		
		grade := execResult.Output.(map[string]interface{})
		
		status := "❌"
		if grade["passed"].(bool) {
			status = "✅"
		}
		
		fmt.Printf("%s Grade Report for %s:\n", status, grade["student"])
		fmt.Printf("   Score: %.1f\n", grade["score"])
		fmt.Printf("   Grade: %s\n", grade["grade"])
		fmt.Printf("   Status: %s\n", grade["message"])
		
		return nil
	})
	graph.AddNode("display", displayNode)

	// End node
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect nodes
	graph.AddEdge("start", "grader", 1.0)
	graph.AddEdge("grader", "display", 1.0)
	graph.AddEdge("display", "end", 1.0)

	// Create executor
	executor := mlgraph.NewExecutor(graph, mlgraph.DefaultExecutorConfig())

	// Test with different scores
	scores := []struct {
		name  string
		score float64
	}{
		{"Alice", 95.0},
		{"Bob", 72.5},
		{"Charlie", 58.0},
	}

	ctx := context.Background()
	for _, student := range scores {
		state := mlgraph.NewState()
		state.Set("student_data", map[string]interface{}{
			"name":  student.name,
			"score": student.score,
		})
		executor.SetState(state)
		
		if _, err := executor.Run(ctx, "start"); err != nil {
			log.Printf("Error: %v", err)
		}
	}
}

// demoDynamicCode shows dynamic code generation and execution
func demoDynamicCode() {
	fmt.Println("🔧 Demo 4: Dynamic Code Generation")
	fmt.Println("-----------------------------------")

	// Create a graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Start node
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// Generate code based on configuration
	codeGenNode := mlgraph.NewFunctionNode("code_generator", func(ctx context.Context, state *mlgraph.State) error {
		operation, _ := state.Get("operation")
		op := operation.(string)
		
		var code string
		switch op {
		case "fibonacci":
			code = `
				n := int(input["n"].(float64))
				
				fib := make([]int, n)
				if n > 0 {
					fib[0] = 1
				}
				if n > 1 {
					fib[1] = 1
				}
				for i := 2; i < n; i++ {
					fib[i] = fib[i-1] + fib[i-2]
				}
				
				return map[string]interface{}{
					"sequence": fib,
					"count": n,
				}, nil
			`
		case "prime":
			code = `
				limit := int(input["limit"].(float64))
				
				isPrime := func(n int) bool {
					if n < 2 {
						return false
					}
					for i := 2; i*i <= n; i++ {
						if n%i == 0 {
							return false
						}
					}
					return true
				}
				
				primes := []int{}
				for i := 2; i <= limit; i++ {
					if isPrime(i) {
						primes = append(primes, i)
					}
				}
				
				return map[string]interface{}{
					"primes": primes,
					"count": len(primes),
				}, nil
			`
		default:
			code = `return "Unknown operation", nil`
		}
		
		state.Set("generated_code", code)
		return nil
	})
	graph.AddNode("code_generator", codeGenNode)

	// Execute the generated code
	execNode := mlgraph.NewCodeNode("executor", "go")
	execNode.SetCodeFromKey("generated_code")
	execNode.InputKey = "params"
	execNode.OutputKey = "result"
	graph.AddNode("executor", execNode)

	// Display results
	displayNode := mlgraph.NewFunctionNode("display", func(ctx context.Context, state *mlgraph.State) error {
		operation, _ := state.Get("operation")
		result, _ := state.Get("result")
		execResult := result.(*mlgraph.CodeExecutionResult)
		
		if execResult.Error != "" {
			fmt.Printf("❌ Error: %s\n", execResult.Error)
			return nil
		}
		
		fmt.Printf("✅ Operation '%s' completed:\n", operation)
		output := execResult.Output.(map[string]interface{})
		
		if seq, ok := output["sequence"]; ok {
			fmt.Printf("   Fibonacci sequence: %v\n", seq)
		}
		if primes, ok := output["primes"]; ok {
			fmt.Printf("   Prime numbers: %v\n", primes)
		}
		if count, ok := output["count"]; ok {
			fmt.Printf("   Count: %.0f\n", count)
		}
		
		return nil
	})
	graph.AddNode("display", displayNode)

	// End node
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect nodes
	graph.AddEdge("start", "code_generator", 1.0)
	graph.AddEdge("code_generator", "executor", 1.0)
	graph.AddEdge("executor", "display", 1.0)
	graph.AddEdge("display", "end", 1.0)

	// Create executor
	executor := mlgraph.NewExecutor(graph, mlgraph.DefaultExecutorConfig())

	// Test different operations
	operations := []struct {
		op    string
		param map[string]interface{}
	}{
		{"fibonacci", map[string]interface{}{"n": 10.0}},
		{"prime", map[string]interface{}{"limit": 20.0}},
	}

	ctx := context.Background()
	for _, op := range operations {
		state := mlgraph.NewState()
		state.Set("operation", op.op)
		state.Set("params", op.param)
		executor.SetState(state)
		
		if _, err := executor.Run(ctx, "start"); err != nil {
			log.Printf("Error: %v", err)
		}
	}
}

// demoWithLLM shows integration with LLM nodes
func demoWithLLM() {
	fmt.Println("🤖 Demo 5: Code + LLM Integration")
	fmt.Println("----------------------------------")

	// Create a graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Start node
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// Code node to prepare data
	prepNode := mlgraph.NewCodeNode("data_prep", "go")
	prepNode.SetCode(`
		// Simulate data preparation
		data := []map[string]interface{}{
			{"month": "Jan", "sales": 10000.0, "growth": 0.05},
			{"month": "Feb", "sales": 10500.0, "growth": 0.05},
			{"month": "Mar", "sales": 11200.0, "growth": 0.067},
		}
		
		totalSales := 0.0
		avgGrowth := 0.0
		for _, d := range data {
			totalSales += d["sales"].(float64)
			avgGrowth += d["growth"].(float64)
		}
		avgGrowth = avgGrowth / float64(len(data))
		
		return map[string]interface{}{
			"data": data,
			"total_sales": totalSales,
			"avg_growth": avgGrowth * 100,
			"period": "Q1 2024",
		}, nil
	`)
	prepNode.OutputKey = "prepared_data"
	graph.AddNode("data_prep", prepNode)

	// Process results with a function node instead
	processNode := mlgraph.NewFunctionNode("analysis", func(ctx context.Context, state *mlgraph.State) error {
		result, _ := state.Get("prepared_data")
		execResult := result.(*mlgraph.CodeExecutionResult)
		
		if execResult.Error != "" {
			state.Set("analysis", &mlgraph.CodeExecutionResult{
				Error: execResult.Error,
				ExitCode: 1,
			})
			return nil
		}
		
		data := execResult.Output.(map[string]interface{})
		totalSales := data["total_sales"].(float64)
		avgGrowth := data["avg_growth"].(float64)
		
		// Simple projection
		nextQuarterProjection := totalSales * (1 + avgGrowth/100)
		
		analysis := map[string]interface{}{
			"current_total": totalSales,
			"growth_rate": avgGrowth,
			"next_quarter_projection": nextQuarterProjection,
			"recommendation": "Based on current growth, consider increasing inventory",
		}
		
		state.Set("analysis", &mlgraph.CodeExecutionResult{
			Output: analysis,
			ExitCode: 0,
		})
		return nil
	})
	graph.AddNode("analysis", processNode)

	// Display final results
	displayNode := mlgraph.NewFunctionNode("display", func(ctx context.Context, state *mlgraph.State) error {
		prepResult, _ := state.Get("prepared_data")
		prepExec := prepResult.(*mlgraph.CodeExecutionResult)
		
		analysisResult, _ := state.Get("analysis")
		analysisExec := analysisResult.(*mlgraph.CodeExecutionResult)
		
		if prepExec.Error != "" {
			fmt.Printf("❌ Error in data prep: %s\n", prepExec.Error)
			return nil
		}
		if analysisExec.Error != "" {
			fmt.Printf("❌ Error in analysis: %s\n", analysisExec.Error)
			return nil
		}
		
		prep := prepExec.Output.(map[string]interface{})
		analysis := analysisExec.Output.(map[string]interface{})
		
		fmt.Printf("✅ Sales Analysis Report:\n")
		fmt.Printf("   Period: %s\n", prep["period"])
		fmt.Printf("   Total Sales: $%.2f\n", prep["total_sales"])
		fmt.Printf("   Average Growth: %.1f%%\n", prep["avg_growth"])
		fmt.Printf("   Next Quarter Projection: $%.2f\n", analysis["next_quarter_projection"])
		fmt.Printf("   Recommendation: %s\n", analysis["recommendation"])
		
		return nil
	})
	graph.AddNode("display", displayNode)

	// End node
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect nodes
	graph.AddEdge("start", "data_prep", 1.0)
	graph.AddEdge("data_prep", "analysis", 1.0)
	graph.AddEdge("analysis", "display", 1.0)
	graph.AddEdge("display", "end", 1.0)

	// Create executor
	executor := mlgraph.NewExecutor(graph, mlgraph.DefaultExecutorConfig())
	state := mlgraph.NewState()
	executor.SetState(state)

	// Run the graph
	ctx := context.Background()
	if _, err := executor.Run(ctx, "start"); err != nil {
		log.Printf("Error: %v", err)
	}
}