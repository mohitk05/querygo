package main

import (
	"fmt"

	arrow "github.com/apache/arrow-go/v18/arrow"
)

type LogicalPlan interface {
	Schema() *arrow.Schema
	Children() []LogicalPlan
	ToString() string
}

func FormatLogicalPlan(plan LogicalPlan, indent string) string {
	var buf string
	buf += indent + fmt.Sprintf("%s\n", plan.ToString())
	for _, child := range plan.Children() {
		buf += FormatLogicalPlan(child, indent+"  ")
	}
	return buf
}

type LogicalExpr interface {
	/**
	 * Return meta-data about the value that will be produced by this expression
	 * when evaluated against a particular input.
	 */
	ToField(input LogicalPlan) *arrow.Field
	ToString() string
}

type ColumnExpr struct {
	Name string
}

func (c *ColumnExpr) ToField(input LogicalPlan) *arrow.Field {
	schema := input.Schema()
	for _, field := range schema.Fields() {
		if field.Name == c.Name {
			return &field
		}
	}
	return nil
}

func (c *ColumnExpr) ToString() string {
	return fmt.Sprintf("#%s", c.Name)
}

func NewColumnExpr(name string) *ColumnExpr {
	return &ColumnExpr{Name: name}
}

type LiteralStringExpr struct {
	Value string
}

func (l *LiteralStringExpr) ToField(input LogicalPlan) *arrow.Field {
	return &arrow.Field{Name: l.ToString(), Type: &arrow.StringType{}}
}

func (l *LiteralStringExpr) ToString() string {
	return fmt.Sprintf("'%s'", l.Value)
}

func NewLiteralStringExpr(value string) *LiteralStringExpr {
	return &LiteralStringExpr{Value: value}
}

type LiteralLongExpr struct {
	Value int64
}

func (l *LiteralLongExpr) ToField(input LogicalPlan) *arrow.Field {
	return &arrow.Field{Name: l.ToString(), Type: &arrow.Int64Type{}}
}

func (l *LiteralLongExpr) ToString() string {
	return fmt.Sprintf("%d", l.Value)
}

type LiteralDoubleExpr struct {
	Value float64
}

func (l *LiteralDoubleExpr) ToField(input LogicalPlan) *arrow.Field {
	return &arrow.Field{Name: l.ToString(), Type: &arrow.Float64Type{}}
}

func (l *LiteralDoubleExpr) ToString() string {
	return fmt.Sprintf("%f", l.Value)
}

func NewLiteralLongExpr(value int64) *LiteralLongExpr {
	return &LiteralLongExpr{Value: value}
}

func NewLiteralDoubleExpr(value float64) *LiteralDoubleExpr {
	return &LiteralDoubleExpr{Value: value}
}

type BinaryBooleanExprKind int

const (
	Eq = iota
	Neq
	Gt
	GtEq
	Lt
	LtEq
	And
	Or
)

type BinaryExpr struct {
	Name  string
	Left  LogicalExpr
	Op    string
	Right LogicalExpr
}

func (b *BinaryExpr) ToString() string {
	return fmt.Sprintf("(%s %s %s)", b.Left.ToString(), b.Op, b.Right.ToString())
}

type BinaryBooleanExpr struct {
	BinaryExpr
	Kind BinaryBooleanExprKind
}

func (b *BinaryBooleanExpr) ToField(input LogicalPlan) *arrow.Field {
	return &arrow.Field{Name: b.Name, Type: &arrow.BooleanType{}}
}

func NewBinaryBooleanExpr(name string, kind BinaryBooleanExprKind, left LogicalExpr, op string, right LogicalExpr) *BinaryBooleanExpr {
	return &BinaryBooleanExpr{
		BinaryExpr: BinaryExpr{
			Name:  name,
			Left:  left,
			Op:    op,
			Right: right,
		},
		Kind: kind,
	}
}

type BinaryMathExprKind int

const (
	Add = iota
	Subtract
	Multiply
	Divide
	Modulus
)

type BinaryMathExpr struct {
	BinaryExpr
	Kind BinaryMathExprKind
}

func (b *BinaryMathExpr) ToField(input LogicalPlan) *arrow.Field {
	return &arrow.Field{Name: b.Name, Type: b.Left.ToField(input).Type}
}

func NewBinaryMathExpr(name string, kind BinaryMathExprKind, left LogicalExpr, op string, right LogicalExpr) *BinaryMathExpr {
	return &BinaryMathExpr{
		BinaryExpr: BinaryExpr{
			Name:  name,
			Left:  left,
			Op:    op,
			Right: right,
		},
		Kind: kind,
	}
}

type AggregateFunctionKind int

const (
	Sum = iota
	Avg
	Min
	Max
	Count
)

type AggregateExpr struct {
	Name string
	Expr LogicalExpr
	Kind AggregateFunctionKind
}

func (a *AggregateExpr) ToField(input LogicalPlan) *arrow.Field {
	if a.Kind == Count {
		return &arrow.Field{Name: a.Name, Type: &arrow.Int32Type{}}
	}
	return &arrow.Field{Name: a.Name, Type: a.Expr.ToField(input).Type}
}

func (a *AggregateExpr) ToString() string {
	return fmt.Sprintf("%s(%s)", a.Name, a.Expr.ToString())
}

func NewAggregateExpr(name string, kind AggregateFunctionKind, expr LogicalExpr) *AggregateExpr {
	return &AggregateExpr{
		Name: name,
		Expr: expr,
		Kind: kind,
	}
}

type AliasExpr struct {
	Expr  LogicalExpr
	Alias string
}

func (a *AliasExpr) ToField(input LogicalPlan) *arrow.Field {
	return &arrow.Field{Name: a.Alias, Type: a.Expr.ToField(input).Type}
}

func (a *AliasExpr) ToString() string {
	return fmt.Sprintf("%s AS %s", a.Expr.ToString(), a.Alias)
}

func NewAliasExpr(expr LogicalExpr, alias string) *AliasExpr {
	return &AliasExpr{
		Expr:  expr,
		Alias: alias,
	}
}

// Logical Plans

type ScanNode struct {
	path       string
	dataSource DataSource
	projection []string
	schema     *arrow.Schema
}

func (s *ScanNode) Schema() *arrow.Schema {
	return s.schema
}

func (s *ScanNode) Children() []LogicalPlan {
	return nil
}

func (s *ScanNode) ToString() string {
	if s.projection == nil {
		return fmt.Sprintf("Scan(%s), projection=None", s.path)
	}
	return fmt.Sprintf("Scan(%s, projection=%v)", s.path, s.projection)
}

func NewScanNode(path string, dataSource DataSource, projection []string) *ScanNode {
	schema := dataSource.Schema()
	var projectedFields []arrow.Field
	if projection == nil || len(projection) == 0 {
		projectedFields = schema.Fields()
	} else {
		for _, col := range projection {
			for _, field := range schema.Fields() {
				if field.Name == col {
					projectedFields = append(projectedFields, field)
					break
				}
			}
		}
	}
	return &ScanNode{
		path:       path,
		dataSource: dataSource,
		projection: projection,
		schema:     arrow.NewSchema(projectedFields, nil),
	}
}

type SelectionNode struct {
	input  LogicalPlan
	expr   LogicalExpr
	schema *arrow.Schema
}

func (s *SelectionNode) Schema() *arrow.Schema {
	return s.schema
}

func (s *SelectionNode) Children() []LogicalPlan {
	return []LogicalPlan{s.input}
}

func (s *SelectionNode) ToString() string {
	return fmt.Sprintf("Selection(%s)", s.expr.ToString())
}

func NewSelectionNode(input LogicalPlan, expr LogicalExpr) *SelectionNode {
	return &SelectionNode{
		input:  input,
		expr:   expr,
		schema: input.Schema(),
	}
}

type ProjectionNode struct {
	input  LogicalPlan
	exprs  []LogicalExpr
	schema *arrow.Schema
}

func (p *ProjectionNode) Schema() *arrow.Schema {
	return p.schema
}

func (p *ProjectionNode) Children() []LogicalPlan {
	return []LogicalPlan{p.input}
}

func (p *ProjectionNode) ToString() string {
	var exprStrs []string
	for _, expr := range p.exprs {
		exprStrs = append(exprStrs, expr.ToString())
	}
	return fmt.Sprintf("Projection(%s)", exprStrs)
}

func NewProjectionNode(input LogicalPlan, exprs []LogicalExpr) *ProjectionNode {
	var fields []arrow.Field
	for _, expr := range exprs {
		fields = append(fields, *expr.ToField(input))
	}
	return &ProjectionNode{
		input:  input,
		exprs:  exprs,
		schema: arrow.NewSchema(fields, nil),
	}
}

type AggregationNode struct {
	input         LogicalPlan
	groupExpr     []LogicalExpr
	aggregateExpr []LogicalExpr
	schema        *arrow.Schema
}

func (a *AggregationNode) Schema() *arrow.Schema {
	return a.schema
}

func (a *AggregationNode) Children() []LogicalPlan {
	return []LogicalPlan{a.input}
}

func (a *AggregationNode) ToString() string {
	var groupExprStrs []string
	for _, expr := range a.groupExpr {
		groupExprStrs = append(groupExprStrs, expr.ToString())
	}
	var aggExprStrs []string
	for _, expr := range a.aggregateExpr {
		aggExprStrs = append(aggExprStrs, expr.ToString())
	}
	return fmt.Sprintf("Aggregation(groupBy=%v, aggregates=%v)", groupExprStrs, aggExprStrs)
}

func NewAggregationNode(input LogicalPlan, groupExpr []LogicalExpr, aggregateExpr []LogicalExpr) *AggregationNode {
	var fields []arrow.Field
	for _, expr := range groupExpr {
		fields = append(fields, *expr.ToField(input))
	}
	for _, expr := range aggregateExpr {
		fields = append(fields, *expr.ToField(input))
	}
	return &AggregationNode{
		input:         input,
		groupExpr:     groupExpr,
		aggregateExpr: aggregateExpr,
		schema:        arrow.NewSchema(fields, nil),
	}
}

type JoinType int

const (
	InnerJoin = iota
	LeftJoin
	RightJoin
)

type JoinNode struct {
	left      LogicalPlan
	right     LogicalPlan
	joinType  JoinType
	condition [][2]string
	schema    *arrow.Schema
}

func (j *JoinNode) Schema() *arrow.Schema {
	return j.schema
}

func (j *JoinNode) Children() []LogicalPlan {
	return []LogicalPlan{j.left, j.right}
}

func (j *JoinNode) ToString() string {
	var condStrs []string
	for _, cond := range j.condition {
		condStrs = append(condStrs, fmt.Sprintf("%s = %s", cond[0], cond[1]))
	}
	return fmt.Sprintf("Join(type=%v, condition=%v)", j.joinType, condStrs)
}

func NewJoinNode(left LogicalPlan, right LogicalPlan, joinType JoinType, condition [][2]string) *JoinNode {
	var fields []arrow.Field
	fields = append(fields, left.Schema().Fields()...)
	fields = append(fields, right.Schema().Fields()...)
	return &JoinNode{
		left:      left,
		right:     right,
		joinType:  joinType,
		condition: condition,
		schema:    arrow.NewSchema(fields, nil),
	}
}
