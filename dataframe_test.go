package main

import (
	"fmt"
	"testing"
)

func TestDataFrame(t *testing.T) {
	// SELECT name, salary * 1.1 AS new_salary FROM employees WHERE department = 'Engineering'
	ds := NewCsvDataSource("test.csv", nil, true, 1)
	defer ds.Close()

	df := NewDataFrame(NewScanNode("employees.csv", ds, nil)).
		Filter(NewBinaryBooleanExpr("dept_eq_eng", Eq, NewColumnExpr("department"), "=", NewLiteralStringExpr("Engineering"))).
		Project([]LogicalExpr{
			NewColumnExpr("name"),
			NewBinaryMathExpr("salary_mult_1.1", Multiply, NewColumnExpr("salary"), "*", NewLiteralDoubleExpr(1.1)),
		})

	fmt.Println("DataFrame Logical Plan:", FormatLogicalPlan(df.LogicalPlan(), ""))
}

func TestExecutionContext(t *testing.T) {
	ctx := NewExecutionContext("test.csv")
	df := ctx.Csv().
		Project([]LogicalExpr{NewColumnExpr("id"), NewColumnExpr("name")}).
		Filter(NewBinaryBooleanExpr("dept_eq_eng", Eq, NewColumnExpr("department"), "=", NewLiteralStringExpr("Engineering")))

	fmt.Println("ExecutionContext DataFrame Logical Plan:", FormatLogicalPlan(df.LogicalPlan(), ""))
}
