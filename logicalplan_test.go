package main

import (
	"fmt"
	"testing"
)

func TestLogicalPlan1(t *testing.T) {
	// SELECT id, name FROM test.csv WHERE id > 10

	ds := NewCsvDataSource("test.csv", nil, true, 1)
	defer ds.Close()

	scan := NewScanNode("test.csv", ds, []string{"id", "name"})
	selection := NewSelectionNode(scan, NewBinaryBooleanExpr("id_gt_10", GtEq, NewColumnExpr("id"), ">", NewLiteralStringExpr("10")))

	fmt.Println(FormatLogicalPlan(selection, ""))
}

func TestLogicalPlan2(t *testing.T) {
	// SELECT name, salary * 1.1 AS new_salary FROM employees WHERE department = 'Engineering'
	ds := NewCsvDataSource("test.csv", nil, true, 1)
	defer ds.Close()

	scan := NewScanNode("employees.csv", ds, nil)
	selection := NewSelectionNode(scan, NewBinaryBooleanExpr("dept_eq_eng", Eq, NewColumnExpr("department"), "=", NewLiteralStringExpr("Engineering")))
	projection := NewProjectionNode(selection, []LogicalExpr{
		NewColumnExpr("name"),
		NewBinaryMathExpr("salary_mult_1.1", Multiply, NewColumnExpr("salary"), "*", NewLiteralDoubleExpr(1.1)),
	})

	fmt.Println(FormatLogicalPlan(projection, ""))
}
