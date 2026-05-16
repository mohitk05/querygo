package main

import (
	"fmt"
	"testing"

	arrow "github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
)

func TestCsvDataSource(t *testing.T) {
	ds := NewCsvDataSource("test.csv", nil, true, 1)
	defer ds.Close()

	projection := []string{"id", "name"}
	it := ds.Scan(projection)
	rows := 0
	for rb, err := range it {
		if err != nil {
			t.Fatalf("scan returned error: %v", err)
		}

		fmt.Println(rb)

		rows++
		rb.Release()
	}

	if rows == 0 {
		t.Fatal("expected at least one row")
	}
}

func TestParquetDataSource(t *testing.T) {
	ds := NewParquetDataSource("test.parquet")

	defer ds.Close()

	projection := []string{"id", "name"}
	it := ds.Scan(projection)
	rows := 0
	for rb, err := range it {
		if err != nil {
			t.Fatalf("scan returned error: %v", err)
		}

		fmt.Println(rb)

		rows++
		rb.Release()
	}

	if rows == 0 {
		t.Fatal("expected at least one row")
	}
}

func TestInMemoryDataSource(t *testing.T) {
	schema := arrow.NewSchema([]arrow.Field{
		{Name: "id", Type: arrow.PrimitiveTypes.Int32},
		{Name: "name", Type: arrow.BinaryTypes.String},
	}, nil)

	var data []arrow.RecordBatch
	row1 := array.NewRecordBuilder(memory.NewGoAllocator(), schema)
	row1.Field(0).(*array.Int32Builder).Append(1)
	row1.Field(1).(*array.StringBuilder).Append("Alice")
	data = append(data, row1.NewRecordBatch())
	row1.Release()

	row2 := array.NewRecordBuilder(memory.NewGoAllocator(), schema)
	row2.Field(0).(*array.Int32Builder).Append(2)
	row2.Field(1).(*array.StringBuilder).Append("Bob")
	data = append(data, row2.NewRecordBatch())
	row2.Release()

	ds := NewInMemoryDataSource(schema, data)
	defer ds.Close()

	projection := []string{"id", "name"}
	it := ds.Scan(projection)
	rows := 0
	for rb, err := range it {
		if err != nil {
			t.Fatalf("scan returned error: %v", err)
		}

		fmt.Println(rb)

		rows++
		rb.Release()
	}

	if rows == 0 {
		t.Fatal("expected at least one row")
	}
}
