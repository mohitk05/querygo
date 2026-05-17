package main

import (
	"fmt"
	"testing"
)

func TestParseSQLProjectionAndFilter(t *testing.T) {
	plan := ParseSQL("SELECT id, name FROM test.csv WHERE department = 'Engineering'")
	formatted := FormatLogicalPlan(plan, "")

	fmt.Println("Parsed Logical Plan:\n", formatted)
}

func TestParseSQLAggregation(t *testing.T) {
	plan := ParseSQL("SELECT department, SUM(salary) AS total_salary FROM test.csv WHERE department = 'Engineering' OR department = 'Sales' GROUP BY department")
	formatted := FormatLogicalPlan(plan, "")

	fmt.Println("Parsed Logical Plan:\n", formatted)
}
