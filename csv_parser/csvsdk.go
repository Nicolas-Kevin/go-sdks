package csv_parser

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/transform"
)

// CSVParser 配置解析器
type CSVParser struct {
	FilePath     string
	Separator    rune
	HasHeader    bool
	Encoding     encoding.Encoding // 支持 UTF-8/GBK
	SkipBadLines bool
}

// StructHandler 每行处理回调
type StructHandler func(obj interface{}) error

// ParseStruct 流式解析 CSV 并映射到 struct
func (p *CSVParser) ParseStruct(slicePtr interface{}, handler StructHandler) error {
	v := reflect.ValueOf(slicePtr)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("slicePtr 必须是 slice 指针")
	}
	sliceVal := v.Elem()

	file, err := os.Open(p.FilePath)
	if err != nil {
		return err
	}
	defer file.Close()

	var reader io.Reader = file
	if p.Encoding != nil {
		reader = transform.NewReader(file, p.Encoding.NewDecoder())
	}

	bufReader := bufio.NewReader(reader)
	csvReader := csv.NewReader(bufReader)
	csvReader.Comma = p.Separator
	csvReader.ReuseRecord = true

	var headers []string
	if p.HasHeader {
		headers, err = csvReader.Read()
		if err != nil {
			return fmt.Errorf("读取头行失败: %w", err)
		}
		// 去掉 BOM
		if len(headers) > 0 {
			headers[0] = strings.TrimPrefix(headers[0], "\uFEFF")
		}
	} else {
		headers = nil
	}

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			if p.SkipBadLines {
				continue
			}
			return err
		}

		// 如果没有列名，自动生成 col_0, col_1...
		if headers == nil {
			headers = make([]string, len(record))
			for i := range record {
				headers[i] = fmt.Sprintf("col_%d", i)
			}
		}

		// 创建 struct
		elem := reflect.New(sliceVal.Type().Elem()).Elem()
		for i := 0; i < elem.NumField(); i++ {
			field := elem.Type().Field(i)
			tag := field.Tag.Get("csv")
			if tag == "" && i < len(headers) {
				tag = headers[i]
			}
			if tag != "" {
				for j, h := range headers {
					if tag == h && j < len(record) {
						elem.Field(i).SetString(record[j])
						break
					}
				}
			}
		}

		if handler != nil {
			if err := handler(elem.Interface()); err != nil {
				if !p.SkipBadLines {
					return err
				}
			}
		}

		// 添加到 slice
		sliceVal.Set(reflect.Append(sliceVal, elem))
	}

	return nil
}
