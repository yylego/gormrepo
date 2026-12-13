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

func (c *Student) Columns() *StudentColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Student) TableColumns(decoration gormcnm.ColumnNameDecoration) *StudentColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &StudentColumns{}
	cols.ModelColumns.ID = gormcnm.Cmn(c.ID, "id", decoration)
	cols.ModelColumns.CreatedAt = gormcnm.Cmn(c.CreatedAt, "created_at", decoration)
	cols.ModelColumns.UpdatedAt = gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration)
	cols.ModelColumns.DeletedAt = gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration)
	cols.Name = gormcnm.Cmn(c.Name, "name", decoration)
	cols.Contact.Phone = gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration)
	cols.Contact.Address = gormcnm.Cmn(c.Contact.Address, "contact_address", decoration)
	cols.Backup.Phone = gormcnm.Cmn(c.Backup.Phone, "backup_phone", decoration)
	cols.Backup.Address = gormcnm.Cmn(c.Backup.Address, "backup_address", decoration)
	return cols
}

type StudentColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ModelColumns
	Name    gormcnm.ColumnName[string]
	Contact ContactColumns
	Backup  ContactColumns
}

func (c *Coach) Columns() *CoachColumns {
	return c.TableColumns(gormcnm.NewPlainDecoration())
}

func (c *Coach) TableColumns(decoration gormcnm.ColumnNameDecoration) *CoachColumns {
	// Auto-generated: column mapping in table operations. DO NOT EDIT. // 自动生成：表操作的列映射。请勿编辑。
	cols := &CoachColumns{}
	cols.ModelColumns.ID = gormcnm.Cmn(c.ID, "id", decoration)
	cols.ModelColumns.CreatedAt = gormcnm.Cmn(c.CreatedAt, "created_at", decoration)
	cols.ModelColumns.UpdatedAt = gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration)
	cols.ModelColumns.DeletedAt = gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration)
	cols.Name = gormcnm.Cmn(c.Name, "name", decoration)
	cols.Subject = gormcnm.Cmn(c.Subject, "subject", decoration)
	cols.Contact.Phone = gormcnm.Cmn(c.Contact.Phone, "contact_phone", decoration)
	cols.Contact.Address = gormcnm.Cmn(c.Contact.Address, "contact_address", decoration)
	return cols
}

type CoachColumns struct {
	// Auto-generated: embedding operation functions to make it simple to use. DO NOT EDIT. // 自动生成：嵌入操作函数便于使用。请勿编辑。
	gormcnm.ColumnOperationClass
	// Auto-generated: column names and types in database table. DO NOT EDIT. // 自动生成：数据库表的列名和类型。请勿编辑。
	ModelColumns
	Name    gormcnm.ColumnName[string]
	Subject gormcnm.ColumnName[string]
	Contact ContactColumns
}

// GORMCNGEN: nested columns. DO NOT EDIT.
type ContactColumns struct {
	Phone   gormcnm.ColumnName[string]
	Address gormcnm.ColumnName[string]
}

// GORMCNGEN: nested columns. DO NOT EDIT.
type ModelColumns struct {
	ID        gormcnm.ColumnName[uint]
	CreatedAt gormcnm.ColumnName[time.Time]
	UpdatedAt gormcnm.ColumnName[time.Time]
	DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
}
