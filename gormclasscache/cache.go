// Package gormclasscache caches the columns of each struct type, indexed with the type itself
// The columns belong to the struct type and not to the table: two structs on one table
// (one with each column, one with a few) have separate columns
//
// gormclasscache 按结构体类型缓存列定义，缓存的键就是类型
// 列定义属于结构体类型而不是表名，同一张表上的两个结构体（全部字段的和只取部分字段的）各有各的列定义
package gormclasscache

import (
	"reflect"
	"sync"

	"github.com/yylego/gormrepo/gormclass"
	"github.com/yylego/mutexmap"
	"github.com/yylego/mutexmap/cachemap"
	"github.com/yylego/rese"
)

// UmcV1 caches the columns of each struct type, so Columns runs just once on each type
// UmcV1 按结构体类型缓存列定义，每种类型只调用一次 Columns
func UmcV1[MOD gormclass.ColumnsInterface[CLS], CLS any](one MOD, cache *cachemap.Map[reflect.Type, any]) (MOD, CLS) {
	// cachemap turns a panic in Columns into an error, so assert it instead of dropping it
	// cachemap 会把 Columns 里的 panic 收成 error 返回，因此要断言，不能丢弃
	columns := rese.V1(cache.Getset(reflect.TypeFor[MOD](), func() (any, error) {
		return one.Columns(), nil
	}))
	return one, columns.(CLS)
}

// UmcV2 caches the columns of each struct type, so Columns runs just once on each type
// UmcV2 按结构体类型缓存列定义，每种类型只调用一次 Columns
func UmcV2[MOD gormclass.ColumnsInterface[CLS], CLS any](one MOD, cache *mutexmap.Map[reflect.Type, any]) (MOD, CLS) {
	columns, _ := cache.Getset(reflect.TypeFor[MOD](), func() any { // 第二个返回值是命中/新建状态，不是错误
		return one.Columns()
	})
	return one, columns.(CLS)
}

// UmcV3 caches the columns of each struct type and keeps the first set it stores
// Columns can run more than once on a type when goroutines reach it at the same time
//
// UmcV3 按结构体类型缓存列定义，每种类型只保留一份
// 几个协程同时用到同一种类型时，Columns 可能多次执行
func UmcV3[MOD gormclass.ColumnsInterface[CLS], CLS any](one MOD, cache *sync.Map) (MOD, CLS) {
	structType := reflect.TypeFor[MOD]()
	columns, ok := cache.Load(structType)
	if !ok {
		// LoadOrStore keeps the first one stored, so each goroutine gets the same columns
		// LoadOrStore 只留第一份，各个协程拿到的是同一份
		columns, _ = cache.LoadOrStore(structType, one.Columns())
	}
	return one, columns.(CLS)
}
