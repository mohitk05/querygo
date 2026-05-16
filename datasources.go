package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"iter"
	"log"
	"os"
	"slices"
	"strconv"
	"time"

	arrow "github.com/apache/arrow-go/v18/arrow"
	"github.com/apache/arrow-go/v18/arrow/array"
	"github.com/apache/arrow-go/v18/arrow/memory"
	"github.com/parquet-go/parquet-go"
)

func inferArrowType(val string) arrow.DataType {
	if val == "" {
		return arrow.Null
	}

	if _, err := strconv.ParseInt(val, 10, 64); err == nil {
		return arrow.PrimitiveTypes.Int64
	}

	if _, err := strconv.ParseFloat(val, 64); err == nil {
		return arrow.PrimitiveTypes.Float64
	}

	if _, err := strconv.ParseBool(val); err == nil {
		return arrow.FixedWidthTypes.Boolean
	}

	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, fmtStr := range formats {
		if _, err := time.Parse(fmtStr, val); err == nil {
			return arrow.FixedWidthTypes.Timestamp_us
		}
	}

	return &arrow.StringType{}
}

type DataSource interface {
	// Schema() returns the schema of the data, the column names and their types.
	// The query planner uses this during planning to validate queries.
	// If you reference a column that does not exist, the planner can
	// report an error before execution begins.
	Schema() *arrow.Schema
	// Scan(projection) reads the data and returns it as a sequence of record batches.
	// The projection parameter lists which columns to read.
	Scan(projection []string) iter.Seq2[arrow.RecordBatch, error]
	// Close() performs any cleanup for the datasource
	Close()
}

// CSV Datasource - Start

type CsvDataSource struct {
	FilePath  string
	file      *os.File
	schema    *arrow.Schema
	hasHeader bool
	batchSize int
	allocator memory.Allocator
}

func inferSchemaFromCSV(filePath string, hasHeader bool) *arrow.Schema {
	data, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	csvReader := csv.NewReader(bytes.NewReader(data))
	records, err := csvReader.ReadAll()
	if err != nil {
		panic(err)
	}

	var columnNames []string
	var firstRow []string
	if hasHeader && len(records) > 0 {
		columnNames = records[0]
		firstRow = records[1]
	} else {
		for i := 0; i < len(records[0]); i++ {
			columnNames = append(columnNames, fmt.Sprintf("%s%d", "column", i+1))
		}
		firstRow = records[0]
	}

	fields := make([]arrow.Field, len(columnNames))
	for i, name := range columnNames {
		fields[i] = arrow.Field{Name: name, Type: inferArrowType(firstRow[i])}
	}

	return arrow.NewSchema(fields, nil)
}

func NewCsvDataSource(filePath string, schema *arrow.Schema, hasHeader bool, batchSize int) *CsvDataSource {
	if schema == nil {
		schema = inferSchemaFromCSV(filePath, hasHeader)
	}
	return &CsvDataSource{
		FilePath:  filePath,
		file:      nil,
		schema:    schema,
		hasHeader: hasHeader,
		batchSize: batchSize,
		allocator: memory.NewGoAllocator(),
	}
}

func (ds *CsvDataSource) Schema() *arrow.Schema {
	return ds.schema
}

func (ds *CsvDataSource) Scan(projection []string) iter.Seq2[arrow.RecordBatch, error] {
	sourceSchema := ds.Schema()
	readSchema := sourceSchema
	selectedIndices := make([]int, 0, len(sourceSchema.Fields()))
	if len(projection) > 0 {
		var fields []arrow.Field
		for _, col := range projection {
			idx := slices.IndexFunc(sourceSchema.Fields(), func(f arrow.Field) bool {
				return f.Name == col
			})
			if idx == -1 {
				panic("Column not found in schema: " + col)
			}
			fields = append(fields, sourceSchema.Fields()[idx])
			selectedIndices = append(selectedIndices, idx)
		}
		md := readSchema.Metadata()
		var mdp *arrow.Metadata
		if md.Len() > 0 {
			mdp = &md
		}
		readSchema = arrow.NewSchema(fields, mdp)
	} else {
		for i := range sourceSchema.Fields() {
			selectedIndices = append(selectedIndices, i)
		}
	}

	file, err := os.Open(ds.FilePath)
	ds.file = file

	if err != nil {
		fmt.Println("Error:", err)
		return nil
	}

	csvReader := csv.NewReader(file)

	if ds.hasHeader {
		record, err := csvReader.Read()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(record)
	}

	// read rest
	return func(yield func(arrow.RecordBatch, error) bool) {
		for {
			record, err := csvReader.Read()
			if err != nil {
				if err == io.EOF {
					return
				}

				yield(nil, err)
				return
			}

			builder := array.NewRecordBuilder(ds.allocator, readSchema)
			for projectedIdx, sourceIdx := range selectedIndices {
				builder.Field(projectedIdx).AppendValueFromString(record[sourceIdx])
			}

			rb := builder.NewRecordBatch()
			builder.Release()
			if !yield(rb, nil) {
				rb.Release()
				return
			}
		}
	}
}

func (ds *CsvDataSource) Close() {
	if ds.file != nil {
		ds.file.Close()
	}
}

// CSV Datasource - End

// Parquet Data Source - Start

type ParquetDataSource struct {
	FilePath  string
	file      *os.File
	schema    *arrow.Schema
	allocator memory.Allocator
}

func parquetToArrowSchema(schema *parquet.Schema) *arrow.Schema {
	var fields []arrow.Field

	for _, field := range schema.Fields() {
		var arrowType arrow.DataType
		fmt.Println(field.Type().Kind(), parquet.Int64)
		switch field.Type().Kind() {
		case parquet.Boolean:
			arrowType = arrow.FixedWidthTypes.Boolean
		case parquet.Int32:
			arrowType = arrow.PrimitiveTypes.Int32
		case parquet.Int64:
			arrowType = arrow.PrimitiveTypes.Int64
		case parquet.Float:
			arrowType = arrow.PrimitiveTypes.Float32
		case parquet.Double:
			arrowType = arrow.PrimitiveTypes.Float64
		case parquet.ByteArray, parquet.FixedLenByteArray:
			arrowType = arrow.BinaryTypes.String
		default:
			arrowType = arrow.BinaryTypes.String
		}

		fmt.Println(arrowType)

		fields = append(fields, arrow.Field{
			Name:     field.Name(),
			Type:     arrowType,
			Nullable: field.Optional(),
		})
	}

	fmt.Println(fields)

	return arrow.NewSchema(fields, nil)
}

func inferSchemaFromParquet(filePath string) *arrow.Schema {
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		panic(err)
	}

	pf, err := parquet.OpenFile(file, info.Size())
	if err != nil {
		panic(err)
	}

	schema := pf.Schema()
	return parquetToArrowSchema(schema)
}

func NewParquetDataSource(filePath string) *ParquetDataSource {
	return &ParquetDataSource{
		FilePath:  filePath,
		file:      nil,
		schema:    inferSchemaFromParquet(filePath),
		allocator: memory.NewGoAllocator(),
	}
}

func (ds *ParquetDataSource) Scan(projection []string) iter.Seq2[arrow.RecordBatch, error] {
	file, err := os.Open(ds.FilePath)
	if err != nil {
		panic(err)
	}

	info, err := file.Stat()
	if err != nil {
		panic(err)
	}

	ds.file = file
	pf, err := parquet.OpenFile(file, info.Size())
	if err != nil {
		panic(err)
	}

	readSchema := pf.Schema()
	if len(projection) > 0 {
		projectedLayout := make(map[string]parquet.Node)
		for _, field := range pf.Schema().Fields() {
			if slices.Contains(projection, field.Name()) {
				projectedLayout[field.Name()] = field
			}
		}
		readSchema = parquet.NewSchema(pf.Schema().Name(), parquet.Group(projectedLayout))
	}

	reader := parquet.NewReader(pf, readSchema)
	readArrowSchema := parquetToArrowSchema(readSchema)

	return func(yield func(arrow.RecordBatch, error) bool) {
		for {
			rows := make([]parquet.Row, 1)
			_, err := reader.ReadRows(rows)

			if err != nil {
				if err == io.EOF {
					return
				}

				yield(nil, err)
				return
			}

			builder := array.NewRecordBuilder(ds.allocator, readArrowSchema)

			rows[0].Range(func(columnIndex int, columnValues []parquet.Value) bool {
				builder.Field(columnIndex).AppendValueFromString(columnValues[0].String())
				return true
			})

			rb := builder.NewRecordBatch()
			builder.Release()
			if !yield(rb, nil) {
				rb.Release()
				return
			}
		}
	}
}

func (ds *ParquetDataSource) Schema() *arrow.Schema {
	return ds.schema
}

func (ds *ParquetDataSource) Close() {
	if ds.file != nil {
		ds.file.Close()
	}
}

// Parquet Datasource - End

// InMemoryDataSource - Start

type InMemoryDataSource struct {
	allocator memory.Allocator
	schema    *arrow.Schema
	data      []arrow.RecordBatch
}

func NewInMemoryDataSource(schema *arrow.Schema, data []arrow.RecordBatch) *InMemoryDataSource {
	return &InMemoryDataSource{
		schema:    schema,
		allocator: memory.NewGoAllocator(),
		data:      data,
	}
}

func (ds *InMemoryDataSource) Schema() *arrow.Schema {
	return ds.schema
}

func (ds *InMemoryDataSource) Scan(projection []string) iter.Seq2[arrow.RecordBatch, error] {
	return func(yield func(arrow.RecordBatch, error) bool) {
		for _, rb := range ds.data {
			if !yield(rb, nil) {
				return
			}
		}
	}
}

func (ds *InMemoryDataSource) Close() {}

// InMemoryDataSource - End
