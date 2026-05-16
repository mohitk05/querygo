package main

import arrow "github.com/apache/arrow-go/v18/arrow"

type DataFrame struct {
	plan LogicalPlan
}

func (df *DataFrame) Project(expr []LogicalExpr) *DataFrame {
	return &DataFrame{
		plan: NewProjectionNode(df.plan, expr),
	}
}

func (df *DataFrame) Filter(expr LogicalExpr) *DataFrame {
	return &DataFrame{
		plan: NewSelectionNode(df.plan, expr),
	}
}

func (df *DataFrame) Aggregate(groupBy []LogicalExpr, aggExprs []LogicalExpr) *DataFrame {
	return &DataFrame{
		plan: NewAggregationNode(df.plan, groupBy, aggExprs),
	}
}

func (df *DataFrame) Join(right *DataFrame, joinType JoinType, conditions [][2]string) *DataFrame {
	return &DataFrame{
		plan: NewJoinNode(df.plan, right.plan, joinType, conditions),
	}
}

func (df *DataFrame) Schema() *arrow.Schema {
	return df.plan.Schema()
}

func (df *DataFrame) LogicalPlan() LogicalPlan {
	return df.plan
}

func NewDataFrame(plan LogicalPlan) *DataFrame {
	return &DataFrame{plan: plan}
}

type ExecutionContext struct {
	fileName string
}

func NewExecutionContext(fileName string) *ExecutionContext {
	return &ExecutionContext{fileName: fileName}
}

func (ctx *ExecutionContext) Csv() *DataFrame {
	ds := NewCsvDataSource(ctx.fileName, nil, true, 1)
	return NewDataFrame(NewScanNode(ctx.fileName, ds, nil))
}

func (ctx *ExecutionContext) Parquet() *DataFrame {
	ds := NewParquetDataSource(ctx.fileName)
	return NewDataFrame(NewScanNode(ctx.fileName, ds, nil))
}
