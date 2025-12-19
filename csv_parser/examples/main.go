// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"github.com/Nicolas-Kevin/go-sdks/csv_parser"
	"log"

	"golang.org/x/text/encoding/simplifiedchinese"
)

// 定义结构体，csv tag 对应列名
type Sample struct {
	Sha256    string `csv:"col_0"`
	Md5       string `csv:"col_1"`
	VirusName string `csv:"col_2"`
}

func main() {
	parser := &csv_parser.CSVParser{
		FilePath:     "/Users/kevin/Downloads/test19_1.csv",
		Separator:    ',',
		HasHeader:    false,
		Encoding:     simplifiedchinese.GBK,
		SkipBadLines: true,
	}

	var results []Sample
	err := parser.ParseStruct(&results, func(obj interface{}) error {
		if obj == nil {
			return nil
		}
		s := obj.(Sample)
		fmt.Println("解析结构体:", s)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("解析完成，总行数:", len(results))
}
