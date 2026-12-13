// Code generated using gormcngen. DO NOT EDIT.
// This file was auto generated via github.com/yylego/gormcngen

//go:build !gormcngen_generate

// Generated from: models.gen_test.go:30 -> models.TestGenerateModels
// ========== GORMCNGEN:DO-NOT-EDIT-MARKER:END ==========

package models

import (
	"time"

	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
)

func (c *Account) Columns() *AccountColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Account) TableColumns(decoration gormcnm.ColumnNameDecoration) *AccountColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &AccountColumns{}
	cols.ModelColumns.ID = gormcnm.Cmn(c.ID, "id", decoration)
	cols.ModelColumns.CreatedAt = gormcnm.Cmn(c.CreatedAt, "created_at", decoration)
	cols.ModelColumns.UpdatedAt = gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration)
	cols.ModelColumns.DeletedAt = gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration)
	cols.Username = gormcnm.Cmn(c.Username, "username", decoration)
	cols.Password = gormcnm.Cmn(c.Password, "password", decoration)
	cols.Nickname = gormcnm.Cmn(c.Nickname, "nickname", decoration)
	return cols
}

type AccountColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ModelColumns
	Username gormcnm.ColumnName[string]
	Password gormcnm.ColumnName[string]
	Nickname gormcnm.ColumnName[string]
}

func (c *Example) Columns() *ExampleColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Example) TableColumns(decoration gormcnm.ColumnNameDecoration) *ExampleColumns {
	return &ExampleColumns{
		// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
		ID:        gormcnm.Cmn(c.ID, "id", decoration),
		Name:      gormcnm.Cmn(c.Name, "name", decoration),
		Age:       gormcnm.Cmn(c.Age, "age", decoration),
		CreatedAt: gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
		UpdatedAt: gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
	}
}

type ExampleColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ID        gormcnm.ColumnName[int32]
	Name      gormcnm.ColumnName[string]
	Age       gormcnm.ColumnName[int]
	CreatedAt gormcnm.ColumnName[time.Time]
	UpdatedAt gormcnm.ColumnName[time.Time]
}

// GORMCNGEN: nested columns. DO NOT EDIT.
type ModelColumns struct {
	ID        gormcnm.ColumnName[uint]
	CreatedAt gormcnm.ColumnName[time.Time]
	UpdatedAt gormcnm.ColumnName[time.Time]
	DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
}
